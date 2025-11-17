package metrics

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/pkg/types"
)

// AccessibilityChecker checks accessibility compliance
type AccessibilityChecker struct {
	browser *browser.Browser
}

// NewAccessibilityChecker creates a new accessibility checker
func NewAccessibilityChecker(b *browser.Browser) *AccessibilityChecker {
	return &AccessibilityChecker{browser: b}
}

// CheckAccessibility performs accessibility checks on the current page
func (ac *AccessibilityChecker) CheckAccessibility(ctx context.Context) (*types.AccessibilityMetrics, error) {
	slog.Info("Checking accessibility")

	metrics := &types.AccessibilityMetrics{
		Violations: []types.AccessibilityViolation{},
		Warnings:    []types.AccessibilityWarning{},
	}

	// Check for ARIA labels
	ariaLabels, err := ac.checkARIALabels()
	if err != nil {
		slog.Warn("Failed to check ARIA labels", "error", err)
	} else {
		metrics.ARIALabels = ariaLabels
	}

	// Check keyboard navigation
	keyboardNavigable, err := ac.checkKeyboardNavigation()
	if err != nil {
		slog.Warn("Failed to check keyboard navigation", "error", err)
	} else {
		metrics.KeyboardNavigable = keyboardNavigable
	}

	// Check for common accessibility violations
	violations, warnings, err := ac.checkCommonViolations()
	if err != nil {
		slog.Warn("Failed to check common violations", "error", err)
	} else {
		metrics.Violations = violations
		metrics.Warnings = warnings
	}

	// Calculate accessibility score
	metrics.Score = ac.calculateScore(metrics)

	return metrics, nil
}

// checkARIALabels counts elements with ARIA labels
func (ac *AccessibilityChecker) checkARIALabels() (int, error) {
	js := `
	(function() {
		const elements = document.querySelectorAll('[aria-label], [aria-labelledby], [role]');
		return elements.length;
	})();
	`

	var count float64
	if err := ac.browser.Evaluate(js, &count); err != nil {
		return 0, fmt.Errorf("failed to check ARIA labels: %w", err)
	}

	return int(count), nil
}

// checkKeyboardNavigation checks if page is keyboard navigable
func (ac *AccessibilityChecker) checkKeyboardNavigation() (bool, error) {
	js := `
	(function() {
		// Check for focusable elements
		const focusable = document.querySelectorAll('a, button, input, select, textarea, [tabindex]:not([tabindex="-1"])');
		return focusable.length > 0;
	})();
	`

	var navigable bool
	if err := ac.browser.Evaluate(js, &navigable); err != nil {
		return false, fmt.Errorf("failed to check keyboard navigation: %w", err)
	}

	return navigable, nil
}

// checkCommonViolations checks for common accessibility violations
func (ac *AccessibilityChecker) checkCommonViolations() ([]types.AccessibilityViolation, []types.AccessibilityWarning, error) {
	js := `
	(function() {
		const violations = [];
		const warnings = [];
		
		// Check for images without alt text
		const images = document.querySelectorAll('img');
		images.forEach(img => {
			if (!img.alt && !img.getAttribute('aria-label')) {
				violations.push({
					rule: 'image-alt',
					severity: 'error',
					element: img.outerHTML.substring(0, 100),
					description: 'Image missing alt text or aria-label'
				});
			}
		});
		
		// Check for form inputs without labels
		const inputs = document.querySelectorAll('input, select, textarea');
		inputs.forEach(input => {
			const id = input.id;
			const label = id ? document.querySelector('label[for="' + id + '"]') : null;
			const ariaLabel = input.getAttribute('aria-label');
			const ariaLabelledBy = input.getAttribute('aria-labelledby');
			
			if (!label && !ariaLabel && !ariaLabelledBy) {
				violations.push({
					rule: 'form-label',
					severity: 'error',
					element: input.outerHTML.substring(0, 100),
					description: 'Form input missing label or aria-label'
				});
			}
		});
		
		// Check for buttons without accessible text
		const buttons = document.querySelectorAll('button');
		buttons.forEach(button => {
			const text = button.textContent.trim();
			const ariaLabel = button.getAttribute('aria-label');
			const ariaLabelledBy = button.getAttribute('aria-labelledby');
			
			if (!text && !ariaLabel && !ariaLabelledBy) {
				violations.push({
					rule: 'button-label',
					severity: 'error',
					element: button.outerHTML.substring(0, 100),
					description: 'Button missing accessible text'
				});
			}
		});
		
		// Check for low contrast (simplified - would need actual color calculation)
		const lowContrastElements = document.querySelectorAll('*');
		warnings.push({
			rule: 'color-contrast',
			element: 'Multiple elements',
			description: 'Color contrast should be verified manually'
		});
		
		return {
			violations: violations,
			warnings: warnings
		};
	})();
	`

	var result map[string]interface{}
	if err := ac.browser.Evaluate(js, &result); err != nil {
		return nil, nil, fmt.Errorf("failed to check violations: %w", err)
	}

	violations := []types.AccessibilityViolation{}
	if vList, ok := result["violations"].([]interface{}); ok {
		for _, v := range vList {
			if vMap, ok := v.(map[string]interface{}); ok {
				violation := types.AccessibilityViolation{}
				if rule, ok := vMap["rule"].(string); ok {
					violation.Rule = rule
				}
				if severity, ok := vMap["severity"].(string); ok {
					violation.Severity = severity
				}
				if element, ok := vMap["element"].(string); ok {
					violation.Element = element
				}
				if desc, ok := vMap["description"].(string); ok {
					violation.Description = desc
				}
				violations = append(violations, violation)
			}
		}
	}

	warnings := []types.AccessibilityWarning{}
	if wList, ok := result["warnings"].([]interface{}); ok {
		for _, w := range wList {
			if wMap, ok := w.(map[string]interface{}); ok {
				warning := types.AccessibilityWarning{}
				if rule, ok := wMap["rule"].(string); ok {
					warning.Rule = rule
				}
				if element, ok := wMap["element"].(string); ok {
					warning.Element = element
				}
				if desc, ok := wMap["description"].(string); ok {
					warning.Description = desc
				}
				warnings = append(warnings, warning)
			}
		}
	}

	return violations, warnings, nil
}

// calculateScore calculates an accessibility score (0-100)
func (ac *AccessibilityChecker) calculateScore(metrics *types.AccessibilityMetrics) float64 {
	score := 100.0

	// Deduct points for violations
	score -= float64(len(metrics.Violations)) * 10

	// Deduct points for warnings
	score -= float64(len(metrics.Warnings)) * 2

	// Bonus for ARIA labels
	if metrics.ARIALabels > 0 {
		score += float64(metrics.ARIALabels) * 0.1
	}

	// Bonus for keyboard navigation
	if metrics.KeyboardNavigable {
		score += 5
	}

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

