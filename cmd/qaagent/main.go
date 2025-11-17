package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"qaagent/internal/agent"
	"qaagent/internal/browser"
	"qaagent/internal/config"
	"qaagent/internal/metrics"
	"qaagent/pkg/types"
	"syscall"
	"time"
)

func main() {
	// Parse command line flags
	url := flag.String("url", "", "URL of the web application to test")
	test := flag.String("test", "", "Natural language test instruction")
	testFile := flag.String("test-file", "", "Path to test file (natural language format)")
	output := flag.String("output", "./reports", "Output directory for test reports")
	headless := flag.Bool("headless", true, "Run browser in headless mode")
	timeout := flag.Int("timeout", 30, "Browser timeout in seconds")
	serve := flag.Bool("serve", false, "Start web server to view reports")
	port := flag.Int("port", 8080, "Port for web server (if -serve is used)")
	flag.Parse()

	// If serve flag is set, start web server
	if *serve {
		startWebServer(*output, *port)
		return
	}

	// Validate required flags
	if *testFile == "" && *test == "" {
		fmt.Fprintf(os.Stderr, "Error: either -test or -test-file flag is required\n")
		flag.Usage()
		os.Exit(1)
	}

	if *url == "" && *testFile == "" {
		fmt.Fprintf(os.Stderr, "Error: -url flag is required when using -test\n")
		flag.Usage()
		os.Exit(1)
	}

	// Set up logging
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Override config with CLI flags
	cfg.BrowserHeadless = *headless
	cfg.BrowserTimeout = *timeout

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		slog.Info("Received interrupt signal, shutting down...")
		cancel()
	}()

	// Run the test
	if *testFile != "" {
		err = runTestFromFile(ctx, cfg, *testFile, *output)
	} else {
		err = runTest(ctx, cfg, *url, *test, *output)
	}

	if err != nil {
		slog.Error("Test execution failed", "error", err)
		os.Exit(1)
	}

	slog.Info("Test execution completed successfully")
	fmt.Printf("\n💡 Tip: Run with -serve flag to view reports in a web browser!\n")
	fmt.Printf("   Example: go run cmd/qaagent/main.go -serve -port 8080\n")
}

func runTest(ctx context.Context, cfg *config.Config, url, testInstruction, outputDir string) error {
	slog.Info("Starting QA Agent", "url", url, "test", testInstruction)

	// Step 1: Create Interpreter Agent
	interpreter, err := agent.NewInterpreterAgent(cfg)
	if err != nil {
		return fmt.Errorf("failed to create interpreter agent: %w", err)
	}
	defer interpreter.Close()

	// Step 2: Parse test instruction
	slog.Info("Parsing test instruction...")
	testPlan, err := interpreter.ParseTestInstruction(ctx, url, testInstruction)
	if err != nil {
		return fmt.Errorf("failed to parse test instruction: %w", err)
	}

	slog.Info("Test plan parsed", "name", testPlan.Name, "steps", len(testPlan.Steps))

	// Step 3: Create browser and executor
	browserInstance, err := browser.NewBrowser(cfg.BrowserHeadless, time.Duration(cfg.BrowserTimeout)*time.Second)
	if err != nil {
		return fmt.Errorf("failed to create browser: %w", err)
	}
	defer browserInstance.Close()

	executorAgent := agent.NewExecutorAgent(browserInstance)
	defer executorAgent.Close()

	// Step 4: Collect metrics collectors
	perfCollector := metrics.NewPerformanceCollector(browserInstance)
	accessibilityChecker := metrics.NewAccessibilityChecker(browserInstance)

	// Step 5: Execute test
	slog.Info("Executing test...")
	execution, err := executorAgent.ExecuteTest(ctx, *testPlan)
	if err != nil {
		return fmt.Errorf("failed to execute test: %w", err)
	}

	// Step 6: Collect metrics
	slog.Info("Collecting metrics...")
	perfMetrics, _ := perfCollector.CollectMetrics(ctx)
	accessibilityMetrics, _ := accessibilityChecker.CheckAccessibility(ctx)

	// Step 7: Prepare report data
	reporterAgent, err := agent.NewReporterAgent(outputDir)
	if err != nil {
		return fmt.Errorf("failed to create reporter agent: %w", err)
	}

	reportData := &types.ReportData{
		Execution:     *execution,
		GeneratedAt:   time.Now(),
		Performance:   *perfMetrics,
		Accessibility: *accessibilityMetrics,
	}

	// Calculate summary
	reportData.Summary = reporterAgent.CalculateSummary(execution)

	// Step 8: Store report in memory (for API access) and optionally save JSON
	StoreReport(reportData)

	// Still save JSON file for persistence (but not HTML)
	timestamp := time.Now().Format("20060102-150405")
	jsonPath := filepath.Join(outputDir, fmt.Sprintf("test-report-%s-%s.json", execution.ID, timestamp))
	jsonData, err := json.MarshalIndent(reportData, "", "  ")
	if err == nil {
		if err := os.WriteFile(jsonPath, jsonData, 0644); err == nil {
			slog.Info("Report JSON saved", "path", jsonPath)
		}
	}

	fmt.Printf("\n✓ Test execution completed!\n")
	fmt.Printf("  Report ID: %s\n", execution.ID)
	fmt.Printf("  Status: %s\n", getStatus(execution.Success))
	fmt.Printf("  Steps: %d passed, %d failed\n",
		countPassed(execution), countFailed(execution))
	fmt.Printf("\n💡 View reports at: http://localhost:8080/api/reports\n")

	return nil
}

func getStatus(success bool) string {
	if success {
		return "✓ PASSED"
	}
	return "✗ FAILED"
}

func countPassed(execution *types.TestExecution) int {
	count := 0
	for _, result := range execution.Results {
		if result.Success {
			count++
		}
	}
	return count
}

func countFailed(execution *types.TestExecution) int {
	count := 0
	for _, result := range execution.Results {
		if !result.Success {
			count++
		}
	}
	return count
}
