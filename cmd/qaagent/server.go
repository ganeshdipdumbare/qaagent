package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"qaagent/internal/config"
	"sort"
	"strings"
)

// startWebServer starts a web server to view reports
func startWebServer(reportsDir string, port int) {
	slog.Info("Starting web server", "port", port, "reports_dir", reportsDir)

	// Ensure reports directory exists
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		slog.Error("Failed to create reports directory", "error", err)
		os.Exit(1)
	}

	// Serve static files (CSS, JS)
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(reportsDir, "assets")))))

	// List reports endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// Try to serve the requested file
			filePath := filepath.Join(reportsDir, r.URL.Path[1:])
			if _, err := os.Stat(filePath); err == nil {
				http.ServeFile(w, r, filePath)
				return
			}
		}

		// List all HTML reports
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>QA Agent Reports</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 40px 20px;
            background: #f7f7f7;
        }
        h1 {
            color: #1a1a1a;
            margin-bottom: 30px;
        }
        .reports-list {
            display: grid;
            gap: 20px;
        }
        .report-item {
            background: white;
            border-radius: 8px;
            padding: 20px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            transition: transform 0.2s;
        }
        .report-item:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        .report-item a {
            text-decoration: none;
            color: #1a1a1a;
        }
        .report-name {
            font-size: 18px;
            font-weight: 600;
            margin-bottom: 8px;
        }
        .report-meta {
            color: #666;
            font-size: 14px;
        }
        .empty {
            text-align: center;
            color: #666;
            padding: 60px 20px;
        }
    </style>
</head>
<body>
    <h1>📊 QA Agent Test Reports</h1>
    <div class="reports-list">
`)

		// Find all HTML reports
		files, err := os.ReadDir(reportsDir)
		if err != nil {
			fmt.Fprintf(w, `<div class="empty">Error reading reports directory: %s</div>`, err)
			fmt.Fprintf(w, "</body></html>")
			return
		}

		var htmlFiles []os.DirEntry
		for _, file := range files {
			if !file.IsDir() && strings.HasSuffix(file.Name(), ".html") {
				htmlFiles = append(htmlFiles, file)
			}
		}

		if len(htmlFiles) == 0 {
			fmt.Fprintf(w, `<div class="empty">No reports found. Run some tests first!</div>`)
		} else {
			// Sort by modification time (newest first)
			sort.Slice(htmlFiles, func(i, j int) bool {
				infoI, _ := htmlFiles[i].Info()
				infoJ, _ := htmlFiles[j].Info()
				return infoI.ModTime().After(infoJ.ModTime())
			})

			for _, file := range htmlFiles {
				info, _ := file.Info()
				fileName := file.Name()
				modTime := info.ModTime().Format("2006-01-02 15:04:05")
				fmt.Fprintf(w, `
        <div class="report-item">
            <a href="/%s">
                <div class="report-name">%s</div>
                <div class="report-meta">Generated: %s</div>
            </a>
        </div>
`, fileName, strings.TrimSuffix(fileName, ".html"), modTime)
			}
		}

		fmt.Fprintf(w, `
    </div>
</body>
</html>`)
	})

	addr := fmt.Sprintf(":%d", port)
	slog.Info("Web server started", "url", fmt.Sprintf("http://localhost%s", addr))
	fmt.Printf("\n🌐 Web server running at http://localhost%s\n", addr)
	fmt.Printf("   Press Ctrl+C to stop\n\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error("Web server failed", "error", err)
		os.Exit(1)
	}
}

// runTestFromFile runs a test from a natural language test file
func runTestFromFile(ctx context.Context, cfg *config.Config, testFilePath, outputDir string) error {
	// Read test file
	content, err := os.ReadFile(testFilePath)
	if err != nil {
		return fmt.Errorf("failed to read test file: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	var url string
	var testInstruction strings.Builder

	// Parse file format:
	// TITLE: Test Name (optional, currently not used but parsed for future use)
	// URL: https://example.com
	// TEST: Natural language test instruction
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}

		if strings.HasPrefix(line, "TITLE:") {
			// Title parsed but not used yet - can be used for report naming
			_ = strings.TrimSpace(strings.TrimPrefix(line, "TITLE:"))
		} else if strings.HasPrefix(line, "URL:") {
			url = strings.TrimSpace(strings.TrimPrefix(line, "URL:"))
		} else if strings.HasPrefix(line, "TEST:") {
			testInstruction.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "TEST:")))
			testInstruction.WriteString(" ")
		} else {
			// Continuation of test instruction
			testInstruction.WriteString(line)
			testInstruction.WriteString(" ")
		}
	}

	if url == "" {
		return fmt.Errorf("URL not found in test file")
	}

	if testInstruction.Len() == 0 {
		return fmt.Errorf("test instruction not found in test file")
	}

	// Run the test
	return runTest(ctx, cfg, url, strings.TrimSpace(testInstruction.String()), outputDir)
}

