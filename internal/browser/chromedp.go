package browser

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/chromedp/chromedp"
)

// Browser wraps Chromedp functionality for web testing
type Browser struct {
	ctx      context.Context
	cancel   context.CancelFunc
	timeout  time.Duration
	headless bool
}

// findChromeExecutable finds the Chrome/Chromium executable path
func findChromeExecutable() string {
	if runtime.GOOS == "darwin" {
		// macOS paths - check for actual .app bundles
		paths := []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
		for _, path := range paths {
			if info, err := os.Stat(path); err == nil {
				// Check if it's actually executable and not a directory
				if !info.IsDir() && (info.Mode()&0111 != 0) {
					return path
				}
			}
		}
	}

	// Try common executable names in PATH, but verify they're real executables
	names := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			// Check if it's a real executable (not a script wrapper)
			if info, err := os.Stat(path); err == nil {
				// Skip if it's a script (check first few bytes for shebang)
				if !info.IsDir() {
					// Read first few bytes to check for shebang
					file, err := os.Open(path)
					if err == nil {
						buf := make([]byte, 2)
						file.Read(buf)
						file.Close()
						// If it starts with #!, it's likely a script wrapper
						if buf[0] != '#' || buf[1] != '!' {
							// Not a script, use it
							return path
						}
						// If it is a script, try to find the actual executable it points to
						// For now, skip wrapper scripts
					}
				}
			}
		}
	}

	return "" // chromedp will try to auto-detect
}

// NewBrowser creates a new browser instance
func NewBrowser(headless bool, timeout time.Duration) (*Browser, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", headless),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.WindowSize(1920, 1080),
	)

	// Try to find Chrome executable
	chromePath := findChromeExecutable()
	if chromePath != "" {
		opts = append(opts, chromedp.ExecPath(chromePath))
		slog.Info("Using Chrome executable", "path", chromePath)
	} else {
		slog.Info("Chrome executable not found, chromedp will attempt auto-detection")
	}

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	
	// Create context with timeout
	ctx, cancelCtx := chromedp.NewContext(allocCtx, chromedp.WithLogf(slog.Info))

	b := &Browser{
		ctx:      ctx,
		cancel:   func() { cancelCtx(); cancel() },
		timeout:  timeout,
		headless: headless,
	}

	// Set timeout
	ctx, _ = context.WithTimeout(ctx, timeout)

	return b, nil
}

// Context returns the browser context
func (b *Browser) Context() context.Context {
	return b.ctx
}

// Navigate navigates to a URL
func (b *Browser) Navigate(url string) error {
	slog.Info("Navigating to URL", "url", url)
	return chromedp.Run(b.ctx, chromedp.Navigate(url))
}

// WaitReady waits for the page to be ready
func (b *Browser) WaitReady(selector string) error {
	return chromedp.Run(b.ctx, chromedp.WaitVisible(selector))
}

// Close closes the browser
func (b *Browser) Close() error {
	if b.cancel != nil {
		b.cancel()
	}
	return nil
}

// Run executes a set of actions
func (b *Browser) Run(actions ...chromedp.Action) error {
	return chromedp.Run(b.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		for _, action := range actions {
			if err := action.Do(ctx); err != nil {
				return fmt.Errorf("action failed: %w", err)
			}
		}
		return nil
	}))
}

// Screenshot captures a screenshot of the current page
func (b *Browser) Screenshot(selector string) ([]byte, error) {
	var buf []byte
	var err error

	if selector != "" {
		err = chromedp.Run(b.ctx, chromedp.Screenshot(selector, &buf))
	} else {
		err = chromedp.Run(b.ctx, chromedp.CaptureScreenshot(&buf))
	}

	if err != nil {
		return nil, fmt.Errorf("screenshot failed: %w", err)
	}

	return buf, nil
}

// Evaluate evaluates JavaScript and returns the result
func (b *Browser) Evaluate(expression string, result interface{}) error {
	return chromedp.Run(b.ctx, chromedp.Evaluate(expression, result))
}

// Wait waits for a specified duration
func (b *Browser) Wait(duration time.Duration) error {
	return chromedp.Run(b.ctx, chromedp.Sleep(duration))
}

