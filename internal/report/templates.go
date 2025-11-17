package report

import (
	"os"
	"path/filepath"
)

// createDefaultTemplates creates default HTML templates
func createDefaultTemplates(templatesDir string) error {
	dashboardPath := filepath.Join(templatesDir, "dashboard.html")
	if _, err := os.Stat(dashboardPath); os.IsNotExist(err) {
		if err := os.WriteFile(dashboardPath, []byte(getDashboardTemplate()), 0644); err != nil {
			return err
		}
	}
	return nil
}

// getDashboardTemplate returns the HTML template for the dashboard
func getDashboardTemplate() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Test Report - {{.Execution.TestPlan.Name}}</title>
    <link rel="stylesheet" href="assets/styles.css">
</head>
<body>
    <div class="container">
        <header class="header">
            <div class="header-content">
                <div>
                    <h1 class="title">Test Execution Report</h1>
                    <div class="meta">
                        <span class="timestamp">📅 Generated: {{formatTime .GeneratedAt}}</span>
                        <span class="test-name">{{.Execution.TestPlan.Name}}</span>
                    </div>
                </div>
                <div class="header-actions">
                    <button onclick="window.print()" class="btn btn-secondary">
                        🖨️ Print
                    </button>
                    <button onclick="downloadReport()" class="btn btn-primary">
                        ⬇️ Download Report
                    </button>
                </div>
            </div>
            <div class="status-banner {{if .Execution.Success}}success{{else}}error{{end}}">
                <span class="status-icon">{{if .Execution.Success}}✓{{else}}✗{{end}}</span>
                <span class="status-text">{{if .Execution.Success}}All Tests Passed{{else}}Some Tests Failed{{end}}</span>
                <span class="status-stats">{{.Summary.PassedSteps}}/{{.Summary.TotalSteps}} steps passed</span>
            </div>
        </header>

        <div class="summary-cards">
            <div class="card">
                <div class="card-header">
                    <h2>📊 Test Summary</h2>
                </div>
                <div class="card-content">
                    <div class="stat">
                        <span class="stat-label">Total Steps</span>
                        <span class="stat-value">{{.Summary.TotalSteps}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Passed</span>
                        <span class="stat-value success">{{.Summary.PassedSteps}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Failed</span>
                        <span class="stat-value error">{{.Summary.FailedSteps}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Success Rate</span>
                        <span class="stat-value">{{percent .Summary.SuccessRate}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Duration</span>
                        <span class="stat-value">{{formatDuration .Summary.TotalDuration}}</span>
                    </div>
                </div>
            </div>

            {{if .Performance}}
            <div class="card">
                <div class="card-header">
                    <h2>⚡ Performance Metrics</h2>
                </div>
                <div class="card-content">
                    <div class="stat">
                        <span class="stat-label">Page Load Time</span>
                        <span class="stat-value">{{formatDuration .Performance.PageLoadTime}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">First Contentful Paint</span>
                        <span class="stat-value">{{formatDuration .Performance.FirstContentfulPaint}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Largest Contentful Paint</span>
                        <span class="stat-value">{{formatDuration .Performance.LargestContentfulPaint}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Time to Interactive</span>
                        <span class="stat-value">{{formatDuration .Performance.TimeToInteractive}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Network Requests</span>
                        <span class="stat-value">{{.Performance.NetworkRequests}}</span>
                    </div>
                </div>
            </div>
            {{end}}

            {{if .Accessibility}}
            <div class="card">
                <div class="card-header">
                    <h2>♿ Accessibility</h2>
                </div>
                <div class="card-content">
                    <div class="stat">
                        <span class="stat-label">Score</span>
                        <span class="stat-value {{if ge .Accessibility.Score 80.0}}success{{else if ge .Accessibility.Score 60.0}}warning{{else}}error{{end}}">
                            {{printf "%.1f" .Accessibility.Score}}/100
                        </span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Violations</span>
                        <span class="stat-value">{{len .Accessibility.Violations}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">Warnings</span>
                        <span class="stat-value">{{len .Accessibility.Warnings}}</span>
                    </div>
                    <div class="stat">
                        <span class="stat-label">ARIA Labels</span>
                        <span class="stat-value">{{.Accessibility.ARIALabels}}</span>
                    </div>
                </div>
            </div>
            {{end}}
        </div>

        <div class="test-details">
            <h2>Test Steps</h2>
            <div class="steps-list">
                {{range $index, $result := .Execution.Results}}
                <div class="step-item {{if $result.Success}}success{{else}}error{{end}}">
                    <div class="step-header">
                        <span class="step-number">{{add $index 1}}</span>
                        <div class="step-info">
                            {{range $plan := $.Execution.TestPlan.Steps}}
                                {{if eq $plan.ID $result.StepID}}
                                    <div class="step-title">
                                        <span class="step-action">{{$plan.Type}}</span>
                                        {{if $plan.Description}}
                                            <span class="step-description">{{$plan.Description}}</span>
                                        {{end}}
                                    </div>
                                    {{if $plan.Selector}}
                                        <div class="step-details">
                                            <strong>Selector:</strong> <code>{{$plan.Selector}}</code>
                                        </div>
                                    {{end}}
                                    {{if $plan.Value}}
                                        <div class="step-details">
                                            <strong>Value:</strong> <code>{{$plan.Value}}</code>
                                        </div>
                                    {{end}}
                                    {{if $plan.Expected}}
                                        <div class="step-details">
                                            <strong>Expected:</strong> 
                                            {{range $key, $value := $plan.Expected}}
                                                <code>{{$key}}: {{$value}}</code>
                                            {{end}}
                                        </div>
                                    {{end}}
                                {{end}}
                            {{end}}
                        </div>
                        <span class="step-status">
                            {{if $result.Success}}✓ Passed{{else}}✗ Failed{{end}}
                        </span>
                        <span class="step-duration">{{formatDuration $result.Duration}}</span>
                    </div>
                    {{if $result.Error}}
                    <div class="step-error">
                        <strong>Error:</strong> {{$result.Error}}
                    </div>
                    {{end}}
                    {{if $result.Screenshot}}
                    <div class="step-screenshot">
                        <div class="screenshot-label">Screenshot captured at this step:</div>
                        <img src="data:image/png;base64,{{$result.Screenshot}}" alt="Screenshot for {{$result.StepID}}" />
                    </div>
                    {{end}}
                </div>
                {{end}}
            </div>
        </div>

        {{if .VisualDiffs}}
        <div class="visual-diffs">
            <h2>Visual Differences</h2>
            {{range .VisualDiffs}}
            <div class="diff-item">
                <h3>Step: {{.StepID}}</h3>
                <div class="diff-images">
                    <div class="diff-image">
                        <h4>Before</h4>
                        <img src="data:image/png;base64,{{.BeforeImage}}" alt="Before" />
                    </div>
                    <div class="diff-image">
                        <h4>After</h4>
                        <img src="data:image/png;base64,{{.AfterImage}}" alt="After" />
                    </div>
                    {{if .DiffImage}}
                    <div class="diff-image">
                        <h4>Difference ({{printf "%.2f" .Difference}}%)</h4>
                        <img src="data:image/png;base64,{{.DiffImage}}" alt="Diff" />
                    </div>
                    {{end}}
                </div>
            </div>
            {{end}}
        </div>
        {{end}}

        {{if .Accessibility.Violations}}
        <div class="accessibility-violations">
            <h2>Accessibility Violations</h2>
            <div class="violations-list">
                {{range .Accessibility.Violations}}
                <div class="violation-item">
                    <div class="violation-header">
                        <span class="violation-rule">{{.Rule}}</span>
                        <span class="violation-severity {{.Severity}}">{{.Severity}}</span>
                    </div>
                    <div class="violation-description">{{.Description}}</div>
                    <div class="violation-element">{{.Element}}</div>
                </div>
                {{end}}
            </div>
        </div>
        {{end}}
    </div>

    <script src="assets/dashboard.js"></script>
</body>
</html>`
}
