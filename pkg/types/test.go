package types

import "time"

// TestStep represents a single step in a test plan
type TestStep struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"` // navigate, click, type, wait, assert, etc.
	Description string                 `json:"description"`
	Selector    string                 `json:"selector,omitempty"`
	Value       string                 `json:"value,omitempty"`
	Timeout     int                    `json:"timeout,omitempty"` // seconds
	Expected    map[string]interface{} `json:"expected,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// TestPlan represents a complete test plan parsed from natural language
type TestPlan struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	URL         string     `json:"url"`
	Steps       []TestStep `json:"steps"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TestResult represents the result of executing a test step
type TestResult struct {
	StepID      string                 `json:"step_id"`
	Success     bool                   `json:"success"`
	Error       string                 `json:"error,omitempty"`
	Duration    time.Duration          `json:"duration"`
	Screenshot  string                 `json:"screenshot,omitempty"` // base64 or path
	Metrics     map[string]interface{} `json:"metrics,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
}

// TestExecution represents a complete test execution
type TestExecution struct {
	ID          string       `json:"id"`
	TestPlan   TestPlan     `json:"test_plan"`
	Results    []TestResult  `json:"results"`
	StartTime  time.Time     `json:"start_time"`
	EndTime    time.Time     `json:"end_time"`
	Duration   time.Duration `json:"duration"`
	Success    bool         `json:"success"`
	Error      string       `json:"error,omitempty"`
}

