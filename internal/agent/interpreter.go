package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"qaagent/internal/config"
	"qaagent/pkg/types"

	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

// InterpreterAgent parses natural language test instructions into structured test plans
type InterpreterAgent struct {
	model model.LLM
}

// NewInterpreterAgent creates a new interpreter agent
func NewInterpreterAgent(cfg *config.Config) (*InterpreterAgent, error) {
	ctx := context.Background()

	// Create Gemini model
	clientConfig := &genai.ClientConfig{
		APIKey: cfg.GoogleAPIKey,
	}

	// Use gemini-2.5-flash
	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	return &InterpreterAgent{
		model: model,
	}, nil
}

// ParseTestInstruction parses natural language test instruction into a test plan
func (ia *InterpreterAgent) ParseTestInstruction(ctx context.Context, url string, instruction string) (*types.TestPlan, error) {
	slog.Info("Parsing test instruction", "url", url, "instruction", instruction)

	systemPrompt := `You are a test plan interpreter. Your task is to parse natural language test instructions 
into a structured JSON test plan format.

The test plan should have the following structure:
{
  "name": "Test name",
  "description": "Test description",
  "url": "URL to test",
  "steps": [
    {
      "id": "step-1",
      "type": "navigate|click|type|wait|assert|scroll|hover|screenshot",
      "description": "Step description",
      "selector": "CSS selector or XPath (if needed)",
      "value": "Value to type or URL (if needed)",
      "timeout": 10,
      "expected": {
        "visible": true,
        "text": "expected text",
        "equals": "exact text",
        "contains": "substring",
        "attribute": {"name": "href", "value": "https://example.com"},
        "url": "expected URL substring"
      },
      "metadata": {}
    }
  ]
}

Step types:
- navigate: Navigate to a URL (use "value" field for URL)
- click: Click on an element (use "selector" field)
- type: Type text into an element (use "selector" and "value" fields)
- wait: Wait for element or duration (use "selector" or "value" with duration like "5s")
- assert: Assert something about the page (use "expected" field)
- scroll: Scroll to an element (use "selector" field)
- hover: Hover over an element (use "selector" field)
- screenshot: Capture a screenshot (use "selector" for element or empty for full page)

Return ONLY valid JSON, no markdown formatting or explanations.`

	userPrompt := fmt.Sprintf(`Parse the following test instruction into a structured test plan:

URL: %s
Test Instruction: %s

Return a valid JSON test plan with all steps needed to execute this test.`, url, instruction)

	// Create request using genai.Text helper
	fullPrompt := systemPrompt + "\n\n" + userPrompt
	contents := genai.Text(fullPrompt)
	if len(contents) == 0 {
		return nil, fmt.Errorf("failed to create content")
	}

	req := &model.LLMRequest{
		Contents: contents,
	}

	// Call the model (non-streaming)
	var responseText string
	seq := ia.model.GenerateContent(ctx, req, false)
	for resp, err := range seq {
		if err != nil {
			return nil, fmt.Errorf("model generation failed: %w", err)
		}
		if resp != nil && resp.Content != nil && len(resp.Content.Parts) > 0 {
			for _, part := range resp.Content.Parts {
				if part != nil && part.Text != "" {
					responseText += part.Text
				}
			}
		}
	}

	if responseText == "" {
		return nil, fmt.Errorf("empty response from agent")
	}

	// Extract JSON from response
	jsonStr := extractJSONFromResponse(responseText)

	// Parse JSON into TestPlan
	var plan types.TestPlan
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Set URL if not provided
	if plan.URL == "" {
		plan.URL = url
	}

	slog.Info("Test plan parsed successfully", "plan_name", plan.Name, "steps", len(plan.Steps))

	return &plan, nil
}

// extractJSONFromResponse extracts JSON from agent response
func extractJSONFromResponse(response string) string {
	// Try to find JSON in the response
	// The response might be wrapped in markdown code blocks or have extra text
	start := -1
	end := -1

	// Look for JSON object start
	for i, r := range response {
		if r == '{' {
			start = i
			break
		}
	}

	if start == -1 {
		return response
	}

	// Find matching closing brace
	braceCount := 0
	for i := start; i < len(response); i++ {
		if response[i] == '{' {
			braceCount++
		} else if response[i] == '}' {
			braceCount--
			if braceCount == 0 {
				end = i + 1
				break
			}
		}
	}

	if end == -1 {
		return response[start:]
	}

	return response[start:end]
}

// Close closes the agent
func (ia *InterpreterAgent) Close() error {
	// Agent doesn't need explicit closing
	return nil
}
