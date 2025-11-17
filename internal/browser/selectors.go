package browser

import (
	"fmt"
	"regexp"
	"strings"
)

// SelectorType represents the type of selector
type SelectorType string

const (
	SelectorCSS     SelectorType = "css"
	SelectorXPath   SelectorType = "xpath"
	SelectorText    SelectorType = "text"
	SelectorID      SelectorType = "id"
	SelectorClass   SelectorType = "class"
	SelectorName    SelectorType = "name"
	SelectorRole    SelectorType = "role"
	SelectorLabel   SelectorType = "label"
)

// SelectorResolver resolves different types of selectors to CSS/XPath
type SelectorResolver struct{}

// NewSelectorResolver creates a new selector resolver
func NewSelectorResolver() *SelectorResolver {
	return &SelectorResolver{}
}

// Resolve resolves a selector string to a CSS selector or XPath
func (sr *SelectorResolver) Resolve(selector string) (string, SelectorType, error) {
	// Check if it's already a CSS selector (starts with #, ., or contains spaces/special chars)
	if strings.HasPrefix(selector, "#") || strings.HasPrefix(selector, ".") {
		return selector, SelectorCSS, nil
	}

	// Check if it's an XPath (starts with // or /)
	if strings.HasPrefix(selector, "//") || strings.HasPrefix(selector, "/") {
		return selector, SelectorXPath, nil
	}

	// Check for role selector (role:button, role:link, etc.)
	if strings.HasPrefix(selector, "role:") {
		role := strings.TrimPrefix(selector, "role:")
		return fmt.Sprintf("[role='%s']", role), SelectorCSS, nil
	}

	// Check for label selector (label:Login)
	if strings.HasPrefix(selector, "label:") {
		label := strings.TrimPrefix(selector, "label:")
		// Try to find element by associated label
		return fmt.Sprintf("label:contains('%s')", label), SelectorText, nil
	}

	// Check for text selector (text:Login)
	if strings.HasPrefix(selector, "text:") {
		text := strings.TrimPrefix(selector, "text:")
		return fmt.Sprintf("//*[contains(text(), '%s')]", text), SelectorXPath, nil
	}

	// Check for name attribute (name:username)
	if strings.HasPrefix(selector, "name:") {
		name := strings.TrimPrefix(selector, "name:")
		return fmt.Sprintf("[name='%s']", name), SelectorCSS, nil
	}

	// Check for ID (if it's a simple identifier without special chars)
	if matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9_-]*$`, selector); matched {
		// Try as ID first
		return fmt.Sprintf("#%s", selector), SelectorCSS, nil
	}

	// Default: treat as CSS selector
	return selector, SelectorCSS, nil
}

// Normalize normalizes a selector to a standard format
func (sr *SelectorResolver) Normalize(selector string) string {
	normalized, _, _ := sr.Resolve(selector)
	return normalized
}

// FindByText finds an element by its text content
func (sr *SelectorResolver) FindByText(text string) string {
	return fmt.Sprintf("//*[contains(text(), '%s')]", text)
}

// FindByRole finds an element by its ARIA role
func (sr *SelectorResolver) FindByRole(role string) string {
	return fmt.Sprintf("[role='%s']", role)
}

// FindByLabel finds an element by its label
func (sr *SelectorResolver) FindByLabel(label string) string {
	// First try to find the label element, then get its associated input
	return fmt.Sprintf("//label[contains(text(), '%s')]/following-sibling::input | //label[contains(text(), '%s')]/input", label, label)
}

