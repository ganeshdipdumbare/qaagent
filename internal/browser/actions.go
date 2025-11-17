package browser

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/chromedp/chromedp"
)

// ActionType represents the type of browser action
type ActionType string

const (
	ActionNavigate ActionType = "navigate"
	ActionClick    ActionType = "click"
	ActionTypeText ActionType = "type"
	ActionWait     ActionType = "wait"
	ActionAssert   ActionType = "assert"
	ActionScroll   ActionType = "scroll"
	ActionHover    ActionType = "hover"
)

// ActionExecutor executes browser actions
type ActionExecutor struct {
	browser *Browser
}

// NewActionExecutor creates a new action executor
func NewActionExecutor(browser *Browser) *ActionExecutor {
	return &ActionExecutor{browser: browser}
}

// Execute executes a browser action based on type and parameters
func (ae *ActionExecutor) Execute(actionType ActionType, params map[string]interface{}) error {
	switch actionType {
	case ActionNavigate:
		url, ok := params["url"].(string)
		if !ok {
			return fmt.Errorf("navigate action requires 'url' parameter")
		}
		return ae.browser.Navigate(url)

	case ActionClick:
		selector, ok := params["selector"].(string)
		if !ok {
			return fmt.Errorf("click action requires 'selector' parameter")
		}
		return ae.Click(selector)

	case ActionTypeText:
		selector, ok := params["selector"].(string)
		if !ok {
			return fmt.Errorf("type action requires 'selector' parameter")
		}
		text, ok := params["text"].(string)
		if !ok {
			return fmt.Errorf("type action requires 'text' parameter")
		}
		return ae.TypeText(selector, text)

	case ActionWait:
		if duration, ok := params["duration"].(int); ok {
			return ae.browser.Wait(time.Duration(duration) * time.Second)
		}
		if selector, ok := params["selector"].(string); ok {
			return ae.browser.WaitReady(selector)
		}
		return fmt.Errorf("wait action requires 'duration' or 'selector' parameter")

	case ActionScroll:
		selector, ok := params["selector"].(string)
		if !ok {
			return fmt.Errorf("scroll action requires 'selector' parameter")
		}
		return ae.Scroll(selector)

	case ActionHover:
		selector, ok := params["selector"].(string)
		if !ok {
			return fmt.Errorf("hover action requires 'selector' parameter")
		}
		return ae.Hover(selector)

	default:
		return fmt.Errorf("unknown action type: %s", actionType)
	}
}

// Click clicks on an element
func (ae *ActionExecutor) Click(selector string) error {
	slog.Info("Clicking element", "selector", selector)
	return chromedp.Run(ae.browser.Context(), chromedp.Click(selector, chromedp.NodeVisible))
}

// TypeText types text into an element
func (ae *ActionExecutor) TypeText(selector string, text string) error {
	slog.Info("Typing text", "selector", selector, "text", text)
	return chromedp.Run(ae.browser.Context(),
		chromedp.WaitVisible(selector),
		chromedp.Click(selector),
		chromedp.Clear(selector),
		chromedp.SendKeys(selector, text),
	)
}

// Scroll scrolls to an element
func (ae *ActionExecutor) Scroll(selector string) error {
	slog.Info("Scrolling to element", "selector", selector)
	return chromedp.Run(ae.browser.Context(), chromedp.ScrollIntoView(selector))
}

// Hover hovers over an element
func (ae *ActionExecutor) Hover(selector string) error {
	slog.Info("Hovering over element", "selector", selector)
	// Hover is achieved by moving mouse to element - use JavaScript
	return chromedp.Run(ae.browser.Context(),
		chromedp.Evaluate(fmt.Sprintf(`
			const element = document.querySelector("%s");
			if (element) {
				const event = new MouseEvent('mouseover', { bubbles: true });
				element.dispatchEvent(event);
			}
		`, selector), nil),
	)
}

// GetText retrieves text content from an element
func (ae *ActionExecutor) GetText(selector string) (string, error) {
	var text string
	err := chromedp.Run(ae.browser.Context(),
		chromedp.Text(selector, &text, chromedp.NodeVisible),
	)
	return text, err
}

// GetAttribute retrieves an attribute value from an element
func (ae *ActionExecutor) GetAttribute(selector string, attribute string) (string, error) {
	var value string
	err := chromedp.Run(ae.browser.Context(),
		chromedp.AttributeValue(selector, attribute, &value, nil, chromedp.NodeVisible),
	)
	return value, err
}

// IsVisible checks if an element is visible
func (ae *ActionExecutor) IsVisible(selector string) (bool, error) {
	var visible bool
	err := chromedp.Run(ae.browser.Context(),
		chromedp.WaitVisible(selector, chromedp.ByQuery),
		chromedp.Evaluate(fmt.Sprintf(`document.querySelector("%s") !== null`, selector), &visible),
	)
	if err != nil {
		return false, err
	}
	return visible, nil
}

// WaitForElement waits for an element to appear
func (ae *ActionExecutor) WaitForElement(selector string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ae.browser.Context(), timeout)
	defer cancel()

	return chromedp.Run(ctx, chromedp.WaitVisible(selector))
}

