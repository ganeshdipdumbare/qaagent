package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	GoogleAPIKey string
	LogLevel     string
	BrowserHeadless bool
	BrowserTimeout int // seconds
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Try to load .env file, but don't fail if it doesn't exist
	_ = godotenv.Load()

	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GOOGLE_API_KEY environment variable is required")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	headless := os.Getenv("BROWSER_HEADLESS")
	if headless == "" {
		headless = "true"
	}

	timeout := 30 // default timeout in seconds
	if timeoutStr := os.Getenv("BROWSER_TIMEOUT"); timeoutStr != "" {
		if _, err := fmt.Sscanf(timeoutStr, "%d", &timeout); err != nil {
			slog.Warn("Invalid BROWSER_TIMEOUT, using default", "timeout", timeout)
		}
	}

	return &Config{
		GoogleAPIKey:    apiKey,
		LogLevel:        logLevel,
		BrowserHeadless: headless == "true",
		BrowserTimeout:  timeout,
	}, nil
}

