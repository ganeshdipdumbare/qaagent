package types

// TestFile represents a test file input format
type TestFile struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	URL         string      `json:"url"`
	Steps       []TestStep  `json:"steps"`
}

