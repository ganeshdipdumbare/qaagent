package test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"qaagent/pkg/types"
	"time"
)

// Parser parses and validates test plans
type Parser struct{}

// NewParser creates a new test parser
func NewParser() *Parser {
	return &Parser{}
}

// ParseTestPlan parses a JSON test plan into a TestPlan struct
func (p *Parser) ParseTestPlan(jsonData []byte) (*types.TestPlan, error) {
	var plan types.TestPlan
	if err := json.Unmarshal(jsonData, &plan); err != nil {
		return nil, fmt.Errorf("failed to parse test plan: %w", err)
	}

	// Validate the test plan
	if err := p.ValidateTestPlan(&plan); err != nil {
		return nil, fmt.Errorf("test plan validation failed: %w", err)
	}

	// Set default values
	if plan.ID == "" {
		plan.ID = fmt.Sprintf("test-%d", time.Now().Unix())
	}
	if plan.CreatedAt.IsZero() {
		plan.CreatedAt = time.Now()
	}

	return &plan, nil
}

// ValidateTestPlan validates a test plan structure
func (p *Parser) ValidateTestPlan(plan *types.TestPlan) error {
	if plan.Name == "" {
		return fmt.Errorf("test plan must have a name")
	}

	if plan.URL == "" {
		return fmt.Errorf("test plan must have a URL")
	}

	if len(plan.Steps) == 0 {
		return fmt.Errorf("test plan must have at least one step")
	}

	for i, step := range plan.Steps {
		if err := p.ValidateTestStep(&step, i); err != nil {
			return fmt.Errorf("step %d validation failed: %w", i, err)
		}
	}

	return nil
}

// ValidateTestStep validates a single test step
func (p *Parser) ValidateTestStep(step *types.TestStep, index int) error {
	if step.ID == "" {
		step.ID = fmt.Sprintf("step-%d", index)
	}

	if step.Type == "" {
		return fmt.Errorf("step %d must have a type", index)
	}

	// Validate step type
	validTypes := map[string]bool{
		"navigate": true,
		"click":    true,
		"type":     true,
		"wait":     true,
		"assert":   true,
		"scroll":   true,
		"hover":    true,
		"screenshot": true,
	}

	if !validTypes[step.Type] {
		return fmt.Errorf("step %d has invalid type: %s", index, step.Type)
	}

	// Type-specific validations
	switch step.Type {
	case "navigate":
		if step.Value == "" && step.Selector == "" {
			return fmt.Errorf("navigate step %d must have a URL in 'value' field", index)
		}
	case "click", "hover", "scroll":
		if step.Selector == "" {
			return fmt.Errorf("%s step %d must have a selector", step.Type, index)
		}
	case "type":
		if step.Selector == "" {
			return fmt.Errorf("type step %d must have a selector", index)
		}
		if step.Value == "" {
			return fmt.Errorf("type step %d must have text to type in 'value' field", index)
		}
	case "assert":
		if step.Expected == nil || len(step.Expected) == 0 {
			return fmt.Errorf("assert step %d must have expected values", index)
		}
	}

	// Set default timeout if not specified
	if step.Timeout == 0 {
		step.Timeout = 10 // default 10 seconds
	}

	return nil
}

// ExtractStepsFromNaturalLanguage extracts test steps from natural language
// This is a helper that will be used by the Interpreter Agent
func (p *Parser) ExtractStepsFromNaturalLanguage(instruction string) ([]types.TestStep, error) {
	// This is a placeholder - actual parsing will be done by the LLM agent
	// This function can be used for post-processing or validation
	slog.Info("Extracting steps from natural language", "instruction", instruction)
	
	// The actual parsing will happen in the Interpreter Agent
	// This function can validate or transform the output
	return []types.TestStep{}, nil
}

// NormalizeTestPlan normalizes a test plan (fills in defaults, validates)
func (p *Parser) NormalizeTestPlan(plan *types.TestPlan) error {
	if plan.ID == "" {
		plan.ID = fmt.Sprintf("test-%d", time.Now().Unix())
	}

	if plan.CreatedAt.IsZero() {
		plan.CreatedAt = time.Now()
	}

	for i := range plan.Steps {
		if plan.Steps[i].ID == "" {
			plan.Steps[i].ID = fmt.Sprintf("step-%d", i)
		}
		if plan.Steps[i].Timeout == 0 {
			plan.Steps[i].Timeout = 10
		}
	}

	return p.ValidateTestPlan(plan)
}

