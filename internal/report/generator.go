package report

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"os"
	"path/filepath"
	"qaagent/pkg/types"
	"time"
)

// Generator generates HTML test reports
type Generator struct {
	outputDir string
	templates *template.Template
}

// NewGenerator creates a new report generator
func NewGenerator(outputDir string) (*Generator, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create templates directory if it doesn't exist
	templatesDir := filepath.Join(outputDir, "templates")
	if err := os.MkdirAll(templatesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create templates directory: %w", err)
	}

	// Create assets directory
	assetsDir := filepath.Join(outputDir, "assets")
	if err := os.MkdirAll(assetsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create assets directory: %w", err)
	}

	// Load templates
	tmpl, err := loadTemplates(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to load templates: %w", err)
	}

	return &Generator{
		outputDir: outputDir,
		templates: tmpl,
	}, nil
}

// Generate generates an HTML report from test execution data
func (g *Generator) Generate(data *types.ReportData) (string, error) {
	slog.Info("Generating HTML report", "test_id", data.Execution.ID)

	// Ensure assets are written
	if err := g.writeAssets(); err != nil {
		return "", fmt.Errorf("failed to write assets: %w", err)
	}

	// Generate report filename
	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("test-report-%s-%s.html", data.Execution.ID, timestamp)
	reportPath := filepath.Join(g.outputDir, filename)

	// Create report file
	file, err := os.Create(reportPath)
	if err != nil {
		return "", fmt.Errorf("failed to create report file: %w", err)
	}
	defer file.Close()

	// Execute template
	if err := g.templates.ExecuteTemplate(file, "dashboard.html", data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	// Also write JSON data for programmatic access
	jsonPath := filepath.Join(g.outputDir, fmt.Sprintf("test-report-%s-%s.json", data.Execution.ID, timestamp))
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err == nil {
		_ = os.WriteFile(jsonPath, jsonData, 0644)
	}

	slog.Info("Report generated", "path", reportPath)

	return reportPath, nil
}

// loadTemplates loads HTML templates
func loadTemplates(templatesDir string) (*template.Template, error) {
	// Create default templates if they don't exist
	if err := createDefaultTemplates(templatesDir); err != nil {
		return nil, err
	}

	// Load dashboard template
	tmplPath := filepath.Join(templatesDir, "dashboard.html")
	tmpl, err := template.New("dashboard.html").Funcs(template.FuncMap{
		"formatDuration": formatDuration,
		"formatTime":     formatTime,
		"percent":        percent,
		"add":            add,
		"ge": func(a, b interface{}) bool {
			af, ok1 := a.(float64)
			bf, ok2 := b.(float64)
			if ok1 && ok2 {
				return af >= bf
			}
			// Handle int to float64 comparison
			if ok1 {
				if bi, ok := b.(int); ok {
					return af >= float64(bi)
				}
			}
			if ok2 {
				if ai, ok := a.(int); ok {
					return float64(ai) >= bf
				}
			}
			return false
		},
	}).ParseFiles(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	return tmpl, nil
}

// writeAssets writes CSS and JS assets
func (g *Generator) writeAssets() error {
	assetsDir := filepath.Join(g.outputDir, "assets")

	// Always write CSS to ensure latest version
	cssPath := filepath.Join(assetsDir, "styles.css")
	if err := os.WriteFile(cssPath, []byte(getCSS()), 0644); err != nil {
		return fmt.Errorf("failed to write CSS: %w", err)
	}

	// Always write JS to ensure latest version
	jsPath := filepath.Join(assetsDir, "dashboard.js")
	if err := os.WriteFile(jsPath, []byte(getJavaScript()), 0644); err != nil {
		return fmt.Errorf("failed to write JS: %w", err)
	}

	return nil
}

// Template helper functions
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func percent(value float64) string {
	return fmt.Sprintf("%.1f%%", value)
}

func add(a, b int) int {
	return a + b
}
