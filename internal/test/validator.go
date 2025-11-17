package test

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/pkg/types"
	"strings"
)

// Validator validates test assertions
type Validator struct {
	actionExecutor *browser.ActionExecutor
	browser        *browser.Browser
}

// NewValidator creates a new validator
func NewValidator(b *browser.Browser) *Validator {
	return &Validator{
		actionExecutor: browser.NewActionExecutor(b),
		browser:        b,
	}
}

// Assert validates an assertion step
func (v *Validator) Assert(ctx context.Context, step types.TestStep) error {
	if step.Expected == nil {
		return fmt.Errorf("assert step must have expected values")
	}

	// Check what we're asserting
	for key, expectedValue := range step.Expected {
		switch key {
		case "visible":
			selector := step.Selector
			if selector == "" {
				return fmt.Errorf("assert visible requires a selector")
			}
			visible, err := v.actionExecutor.IsVisible(selector)
			if err != nil {
				return fmt.Errorf("failed to check visibility: %w", err)
			}
			if expected, ok := expectedValue.(bool); ok {
				if visible != expected {
					return fmt.Errorf("element visibility mismatch: expected %v, got %v", expected, visible)
				}
			}

		case "text":
			selector := step.Selector
			if selector == "" {
				return fmt.Errorf("assert text requires a selector")
			}
			text, err := v.actionExecutor.GetText(selector)
			if err != nil {
				return fmt.Errorf("failed to get text: %w", err)
			}
			if expected, ok := expectedValue.(string); ok {
				if !strings.Contains(text, expected) {
					return fmt.Errorf("text mismatch: expected to contain '%s', got '%s'", expected, text)
				}
			}

		case "equals":
			selector := step.Selector
			if selector == "" {
				return fmt.Errorf("assert equals requires a selector")
			}
			text, err := v.actionExecutor.GetText(selector)
			if err != nil {
				return fmt.Errorf("failed to get text: %w", err)
			}
			if expected, ok := expectedValue.(string); ok {
				if text != expected {
					return fmt.Errorf("text mismatch: expected '%s', got '%s'", expected, text)
				}
			}

		case "contains":
			selector := step.Selector
			if selector == "" {
				return fmt.Errorf("assert contains requires a selector")
			}
			text, err := v.actionExecutor.GetText(selector)
			if err != nil {
				return fmt.Errorf("failed to get text: %w", err)
			}
			if expected, ok := expectedValue.(string); ok {
				if !strings.Contains(text, expected) {
					return fmt.Errorf("text does not contain expected value: '%s' not found in '%s'", expected, text)
				}
			}

		case "attribute":
			selector := step.Selector
			if selector == "" {
				return fmt.Errorf("assert attribute requires a selector")
			}
			// Expected value should be a map: {"name": "href", "value": "https://example.com"}
			if attrMap, ok := expectedValue.(map[string]interface{}); ok {
				attrName, _ := attrMap["name"].(string)
				attrValue, _ := attrMap["value"].(string)
				if attrName == "" {
					return fmt.Errorf("attribute name is required")
				}
				value, err := v.actionExecutor.GetAttribute(selector, attrName)
				if err != nil {
					return fmt.Errorf("failed to get attribute: %w", err)
				}
				if attrValue != "" && value != attrValue {
					return fmt.Errorf("attribute mismatch: expected '%s'='%s', got '%s'", attrName, attrValue, value)
				}
			}

		case "url":
			// Check current URL
			var currentURL string
			err := v.browser.Evaluate("window.location.href", &currentURL)
			if err != nil {
				return fmt.Errorf("failed to get URL: %w", err)
			}
			if expected, ok := expectedValue.(string); ok {
				if !strings.Contains(currentURL, expected) {
					return fmt.Errorf("URL mismatch: expected to contain '%s', got '%s'", expected, currentURL)
				}
			}

		default:
			slog.Warn("Unknown assertion type", "type", key)
		}
	}

	return nil
}

