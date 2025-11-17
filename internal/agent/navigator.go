package agent

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/pkg/types"
)

// NavigatorAgent coordinates browser actions based on test steps
type NavigatorAgent struct {
	browser        *browser.Browser
	actionExecutor *browser.ActionExecutor
	selectorResolver *browser.SelectorResolver
}

// NewNavigatorAgent creates a new navigator agent
func NewNavigatorAgent(b *browser.Browser) *NavigatorAgent {
	return &NavigatorAgent{
		browser:         b,
		actionExecutor:  browser.NewActionExecutor(b),
		selectorResolver: browser.NewSelectorResolver(),
	}
}

// ExecuteStep executes a navigation step
func (na *NavigatorAgent) ExecuteStep(ctx context.Context, step types.TestStep) error {
	slog.Info("Navigator executing step", "step_id", step.ID, "type", step.Type)

	// Resolve selector if needed
	selector := step.Selector
	if selector != "" {
		resolved, _, err := na.selectorResolver.Resolve(selector)
		if err == nil {
			selector = resolved
		}
	}

	// Map step type to browser action type
	actionType := browser.ActionType(step.Type)
	
	// Prepare parameters
	params := make(map[string]interface{})
	if selector != "" {
		params["selector"] = selector
	}
	if step.Value != "" {
		if step.Type == "navigate" {
			params["url"] = step.Value
		} else {
			params["text"] = step.Value
		}
	}
	if step.Timeout > 0 {
		params["duration"] = step.Timeout
	}

	// Execute the action
	if err := na.actionExecutor.Execute(actionType, params); err != nil {
		return fmt.Errorf("failed to execute step %s: %w", step.ID, err)
	}

	return nil
}

// Navigate navigates to a URL
func (na *NavigatorAgent) Navigate(url string) error {
	return na.browser.Navigate(url)
}

// TakeScreenshot captures a screenshot
func (na *NavigatorAgent) TakeScreenshot(selector string) ([]byte, error) {
	return na.browser.Screenshot(selector)
}

