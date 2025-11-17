package agent

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/internal/test"
	"qaagent/pkg/types"
	"time"
)

// ExecutorAgent orchestrates test execution, handles errors, and collects results
type ExecutorAgent struct {
	navigator *NavigatorAgent
	executor  *test.Executor
	browser   *browser.Browser
}

// NewExecutorAgent creates a new executor agent
func NewExecutorAgent(b *browser.Browser) *ExecutorAgent {
	return &ExecutorAgent{
		navigator: NewNavigatorAgent(b),
		executor:  test.NewExecutor(b),
		browser:   b,
	}
}

// ExecuteTest executes a complete test plan
func (ea *ExecutorAgent) ExecuteTest(ctx context.Context, plan types.TestPlan) (*types.TestExecution, error) {
	slog.Info("Executor starting test execution", "test_name", plan.Name, "url", plan.URL)

	// Execute the test plan
	execution, err := ea.executor.ExecutePlan(ctx, plan)
	if err != nil {
		slog.Error("Test execution failed", "error", err)
		return execution, err
	}

	// Calculate summary statistics
	ea.calculateSummary(execution)

	slog.Info("Test execution completed", 
		"test_id", execution.ID,
		"success", execution.Success,
		"duration", execution.Duration,
		"passed", ea.countPassed(execution),
		"failed", ea.countFailed(execution))

	return execution, nil
}

// calculateSummary calculates summary statistics for the execution
func (ea *ExecutorAgent) calculateSummary(execution *types.TestExecution) {
	// Summary is already calculated in the executor, but we can enhance it here
	totalSteps := len(execution.Results)
	passedSteps := ea.countPassed(execution)
	failedSteps := ea.countFailed(execution)

	slog.Info("Test execution summary",
		"total_steps", totalSteps,
		"passed", passedSteps,
		"failed", failedSteps,
		"success_rate", float64(passedSteps)/float64(totalSteps)*100)
}

// countPassed counts passed test steps
func (ea *ExecutorAgent) countPassed(execution *types.TestExecution) int {
	count := 0
	for _, result := range execution.Results {
		if result.Success {
			count++
		}
	}
	return count
}

// countFailed counts failed test steps
func (ea *ExecutorAgent) countFailed(execution *types.TestExecution) int {
	count := 0
	for _, result := range execution.Results {
		if !result.Success {
			count++
		}
	}
	return count
}

// RetryStep retries a failed step
func (ea *ExecutorAgent) RetryStep(ctx context.Context, step types.TestStep, maxRetries int) (*types.TestResult, error) {
	var lastErr error
	var result *types.TestResult

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			slog.Info("Retrying step", "step_id", step.ID, "attempt", i+1)
			time.Sleep(time.Duration(i) * time.Second) // Exponential backoff
		}

		var err error
		result, err = ea.executor.ExecuteStep(ctx, step)
		if err == nil && result.Success {
			return result, nil
		}
		lastErr = err
	}

	if result == nil {
		result = &types.TestResult{
			StepID:    step.ID,
			Success:   false,
			Error:     fmt.Sprintf("failed after %d retries: %v", maxRetries, lastErr),
			Timestamp: time.Now(),
		}
	}

	return result, lastErr
}

// Close closes the browser
func (ea *ExecutorAgent) Close() error {
	return ea.browser.Close()
}

