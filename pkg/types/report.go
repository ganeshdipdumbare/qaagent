package types

import "time"

// ReportData contains all data needed to generate a test report
type ReportData struct {
	Execution    TestExecution          `json:"execution"`
	Summary      ReportSummary          `json:"summary"`
	Performance  PerformanceMetrics    `json:"performance"`
	Accessibility AccessibilityMetrics  `json:"accessibility"`
	VisualDiffs  []VisualDiff          `json:"visual_diffs"`
	GeneratedAt  time.Time             `json:"generated_at"`
}

// ReportSummary provides high-level statistics
type ReportSummary struct {
	TotalSteps    int     `json:"total_steps"`
	PassedSteps   int     `json:"passed_steps"`
	FailedSteps   int     `json:"failed_steps"`
	SuccessRate   float64 `json:"success_rate"`
	TotalDuration time.Duration `json:"total_duration"`
}

// PerformanceMetrics contains performance-related data
type PerformanceMetrics struct {
	PageLoadTime      time.Duration `json:"page_load_time"`
	FirstContentfulPaint time.Duration `json:"first_contentful_paint"`
	LargestContentfulPaint time.Duration `json:"largest_contentful_paint"`
	TimeToInteractive time.Duration `json:"time_to_interactive"`
	TotalBlockingTime time.Duration `json:"total_blocking_time"`
	CumulativeLayoutShift float64 `json:"cumulative_layout_shift"`
	NetworkRequests   int         `json:"network_requests"`
	FailedRequests    int         `json:"failed_requests"`
}

// AccessibilityMetrics contains accessibility test results
type AccessibilityMetrics struct {
	Score           float64                `json:"score"`
	Violations      []AccessibilityViolation `json:"violations"`
	Warnings        []AccessibilityWarning   `json:"warnings"`
	ARIALabels      int                      `json:"aria_labels"`
	KeyboardNavigable bool                   `json:"keyboard_navigable"`
}

// AccessibilityViolation represents an accessibility issue
type AccessibilityViolation struct {
	Rule       string `json:"rule"`
	Severity   string `json:"severity"`
	Element    string `json:"element"`
	Description string `json:"description"`
}

// AccessibilityWarning represents an accessibility warning
type AccessibilityWarning struct {
	Rule        string `json:"rule"`
	Element     string `json:"element"`
	Description string `json:"description"`
}

// VisualDiff represents a visual comparison between states
type VisualDiff struct {
	StepID      string  `json:"step_id"`
	BeforeImage string  `json:"before_image"` // base64 or path
	AfterImage  string  `json:"after_image"`  // base64 or path
	DiffImage   string  `json:"diff_image"`   // base64 or path
	Difference  float64 `json:"difference"`    // percentage difference
}

