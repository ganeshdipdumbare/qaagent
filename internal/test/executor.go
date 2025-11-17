package test

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/pkg/types"
	"time"
)

// Executor executes test steps
type Executor struct {
	browser        *browser.Browser
	actionExecutor *browser.ActionExecutor
	validator      *Validator
}

// NewExecutor creates a new test executor
func NewExecutor(b *browser.Browser) *Executor {
	return &Executor{
		browser:        b,
		actionExecutor: browser.NewActionExecutor(b),
		validator:      NewValidator(b),
	}
}

// ExecuteStep executes a single test step
func (e *Executor) ExecuteStep(ctx context.Context, step types.TestStep) (*types.TestResult, error) {
	startTime := time.Now()
	result := &types.TestResult{
		StepID:    step.ID,
		Timestamp: startTime,
	}

	slog.Info("Executing test step", "step_id", step.ID, "type", step.Type, "description", step.Description)

	var err error
	var screenshot []byte

	switch step.Type {
	case "navigate":
		url := step.Value
		if url == "" {
			url = step.Selector // fallback
		}
		err = e.browser.Navigate(url)
		if err == nil {
			// Wait for page to load
			time.Sleep(2 * time.Second)
		}

	case "click":
		err = e.actionExecutor.Click(step.Selector)

	case "type":
		err = e.actionExecutor.TypeText(step.Selector, step.Value)

	case "wait":
		if step.Selector != "" {
			timeout := time.Duration(step.Timeout) * time.Second
			err = e.actionExecutor.WaitForElement(step.Selector, timeout)
		} else if step.Value != "" {
			// Parse duration from value
			var duration time.Duration
			duration, err = time.ParseDuration(step.Value)
			if err == nil {
				err = e.browser.Wait(duration)
			}
		} else {
			err = e.browser.Wait(time.Duration(step.Timeout) * time.Second)
		}

	case "scroll":
		err = e.actionExecutor.Scroll(step.Selector)

	case "hover":
		err = e.actionExecutor.Hover(step.Selector)

	case "assert":
		err = e.validator.Assert(ctx, step)

	case "screenshot":
		screenshot, err = e.browser.Screenshot(step.Selector)
		if err == nil {
			// Convert to base64 or save to file
			// For now, we'll store the length as metadata
			result.Metrics = map[string]interface{}{
				"screenshot_size": len(screenshot),
			}
		}

	default:
		err = fmt.Errorf("unknown step type: %s", step.Type)
	}

	result.Duration = time.Since(startTime)

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		slog.Error("Test step failed", "step_id", step.ID, "error", err)
	} else {
		result.Success = true
		slog.Info("Test step completed", "step_id", step.ID, "duration", result.Duration)
	}

	// Capture screenshot if not already captured
	if screenshot == nil && result.Success {
		screenshot, _ = e.browser.Screenshot("")
	}

	if len(screenshot) > 0 {
		// Encode screenshot as base64 for embedding in HTML report
		result.Screenshot = base64.StdEncoding.EncodeToString(screenshot)
	}

	return result, nil
}

// ExecutePlan executes a complete test plan
func (e *Executor) ExecutePlan(ctx context.Context, plan types.TestPlan) (*types.TestExecution, error) {
	execution := &types.TestExecution{
		ID:        fmt.Sprintf("exec-%d", time.Now().Unix()),
		TestPlan:  plan,
		StartTime: time.Now(),
		Results:   make([]types.TestResult, 0, len(plan.Steps)),
	}

	slog.Info("Starting test execution", "test_id", execution.ID, "plan_name", plan.Name, "steps", len(plan.Steps))

	// Navigate to the URL first
	if err := e.browser.Navigate(plan.URL); err != nil {
		execution.EndTime = time.Now()
		execution.Duration = execution.EndTime.Sub(execution.StartTime)
		execution.Success = false
		execution.Error = fmt.Sprintf("failed to navigate to URL: %w", err)
		return execution, err
	}

	// Wait a bit for page to load
	time.Sleep(2 * time.Second)

	// Execute each step
	for _, step := range plan.Steps {
		result, err := e.ExecuteStep(ctx, step)
		if err != nil {
			execution.Results = append(execution.Results, *result)
			// Continue with other steps even if one fails
			continue
		}

		execution.Results = append(execution.Results, *result)

		// If step failed and it's critical, we might want to stop
		if !result.Success && step.Metadata != nil {
			if critical, ok := step.Metadata["critical"].(bool); ok && critical {
				slog.Warn("Critical step failed, stopping execution", "step_id", step.ID)
				break
			}
		}
	}

	execution.EndTime = time.Now()
	execution.Duration = execution.EndTime.Sub(execution.StartTime)

	// Determine overall success
	execution.Success = true
	for _, result := range execution.Results {
		if !result.Success {
			execution.Success = false
			execution.Error = fmt.Sprintf("step %s failed: %s", result.StepID, result.Error)
			break
		}
	}

	slog.Info("Test execution completed", "test_id", execution.ID, "success", execution.Success, "duration", execution.Duration)

	return execution, nil
}

