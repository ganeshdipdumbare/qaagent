package agent

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/report"
	"qaagent/pkg/types"
)

// ReporterAgent generates comprehensive test reports
type ReporterAgent struct {
	generator *report.Generator
}

// NewReporterAgent creates a new reporter agent
func NewReporterAgent(outputDir string) (*ReporterAgent, error) {
	generator, err := report.NewGenerator(outputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create report generator: %w", err)
	}

	return &ReporterAgent{
		generator: generator,
	}, nil
}

// GenerateReport generates a comprehensive test report
func (ra *ReporterAgent) GenerateReport(ctx context.Context, execution *types.TestExecution, metrics *types.ReportData) (string, error) {
	slog.Info("Generating test report", "test_id", execution.ID)

	// Prepare report data
	reportData := &types.ReportData{
		Execution:   *execution,
		GeneratedAt: execution.EndTime,
	}

	// Calculate summary
	reportData.Summary = ra.calculateSummary(execution)

	// Add metrics if provided
	if metrics != nil {
		reportData.Performance = metrics.Performance
		reportData.Accessibility = metrics.Accessibility
		reportData.VisualDiffs = metrics.VisualDiffs
	}

	// Generate the report
	reportPath, err := ra.generator.Generate(reportData)
	if err != nil {
		return "", fmt.Errorf("failed to generate report: %w", err)
	}

	slog.Info("Report generated successfully", "path", reportPath)

	return reportPath, nil
}

// calculateSummary calculates summary statistics
func (ra *ReporterAgent) calculateSummary(execution *types.TestExecution) types.ReportSummary {
	totalSteps := len(execution.Results)
	passedSteps := 0
	failedSteps := 0

	for _, result := range execution.Results {
		if result.Success {
			passedSteps++
		} else {
			failedSteps++
		}
	}

	successRate := 0.0
	if totalSteps > 0 {
		successRate = float64(passedSteps) / float64(totalSteps) * 100
	}

	return types.ReportSummary{
		TotalSteps:    totalSteps,
		PassedSteps:   passedSteps,
		FailedSteps:   failedSteps,
		SuccessRate:   successRate,
		TotalDuration: execution.Duration,
	}
}

