# QA Agent - Multi-Agent Testing System 🚀

A world-class multi-agent QA testing system built with Google ADK-Go that interprets natural language test instructions, executes web tests using Chromedp, and generates stunning modern interactive HTML reports.

## ✨ Features

- **🧠 Natural Language Test Instructions**: Describe tests in plain English - no coding required!
- **🤖 Multi-Agent Architecture**: Specialized AI agents for interpretation, navigation, execution, and reporting
- **📸 Advanced Testing Capabilities**: 
  - Screenshots at each step
  - Visual diffing for regression testing
  - Performance metrics (Core Web Vitals)
  - Accessibility testing (WCAG compliance)
- **🎨 Modern Interactive Reports**: Beautiful Linear/Notion-style HTML dashboards with:
  - Animated gradient backgrounds
  - Download and print functionality
  - Detailed step-by-step execution logs
  - Performance and accessibility insights
  - Visual diff comparisons
- **🌐 Browser Automation**: Powered by Chromedp for reliable headless web testing
- **📊 Web Server**: Built-in server to view and browse all test reports

## 🚀 Quick Start

### Prerequisites

- Go 1.25+ installed
- Google API Key for Gemini (get one at [Google AI Studio](https://makersuite.google.com/app/apikey))
- Chrome or Chromium browser installed

### Installation

1. **Clone the repository**:
   ```bash
   git clone <your-repo-url>
   cd qaagent
   ```

2. **Install dependencies**:
   ```bash
   go mod download
   ```

3. **Set up environment variables**:
   ```bash
   # Option 1: Export directly
   export GOOGLE_API_KEY=your_api_key_here
   
   # Option 2: Use .envrc (if using direnv)
   echo "export GOOGLE_API_KEY=your_api_key_here" > .envrc
   direnv allow
   
   # Option 3: Create .env file (requires godotenv)
   echo "GOOGLE_API_KEY=your_api_key_here" > .env
   ```

### Usage

1. **Run a test** (natural language):
   ```bash
   go run ./cmd/qaagent \
     -url https://the-internet.herokuapp.com/ \
     -test "Click on the 'Form Authentication' link and verify the login form appears"
   ```

2. **Run a test from file**:
   ```bash
   go run ./cmd/qaagent -test-file examples/test-form-auth.txt
   ```

3. **View reports in web browser**:
   ```bash
   go run ./cmd/qaagent -serve -port 8080
   # Then open http://localhost:8080 in your browser
   ```

4. **Build the binary**:
   ```bash
   go build -o qaagent ./cmd/qaagent
   ./qaagent -test-file examples/test-form-auth.txt
   ```

## 📝 Test File Format

Create a `.txt` file with natural language test instructions:

```
TITLE: Your Test Name (optional)
URL: https://example.com
TEST: Your natural language test instruction here
```

### Example Test Files

**`examples/test-form-auth.txt`**:
```
TITLE: Form Authentication Test
URL: https://the-internet.herokuapp.com/
TEST: Click on the 'Form Authentication' link and verify the login form appears
```

**`examples/test-checkboxes.txt`**:
```
TITLE: Checkboxes Test
URL: https://the-internet.herokuapp.com/
TEST: Navigate to the checkboxes page, uncheck the first checkbox, and verify it is unchecked
```

The agent will automatically:
- Parse your natural language instructions
- Generate a structured test plan
- Execute each step with screenshots
- Validate assertions
- Generate a comprehensive report

## 🏗️ Architecture

The system uses a multi-agent architecture with specialized components:

### Agents

- **🧠 Test Interpreter Agent**: Uses Google Gemini to parse natural language into structured test plans
- **🌐 Web Navigator Agent**: Controls browser interactions and navigation
- **⚙️ Test Executor Agent**: Orchestrates test execution, captures screenshots, and validates assertions
- **📊 Report Generator Agent**: Creates comprehensive HTML reports with metrics and visualizations

### Components

- **Browser Layer** (`internal/browser/`): Chromedp wrapper for browser automation
- **Metrics Collection** (`internal/metrics/`): Performance, accessibility, and visual diffing
- **Report Generation** (`internal/report/`): HTML template engine with modern styling
- **Test Execution** (`internal/test/`): Test plan execution and validation

## 📊 Report Features

The generated reports include:

- ✅ **Test Summary**: Total steps, passed/failed counts, success rate, duration
- ⚡ **Performance Metrics**: Page load time, FCP, LCP, TTI, network requests
- ♿ **Accessibility Score**: WCAG compliance score, violations, and warnings
- 📸 **Step-by-Step Screenshots**: Visual evidence for each test step
- 🔍 **Visual Diffs**: Pixel-level comparison for regression testing
- 💾 **Download & Print**: Export reports as HTML files

## 🔧 Configuration

Environment variables:

- `GOOGLE_API_KEY` (required): Your Google Gemini API key
- `BROWSER_HEADLESS` (optional): Set to `false` to see browser (default: `true`)
- `BROWSER_TIMEOUT` (optional): Browser timeout in seconds (default: `30`)

## 📦 Dependencies

- [Google ADK-Go](https://github.com/google/adk-go): Multi-agent framework
- [Chromedp](https://github.com/chromedp/chromedp): Chrome DevTools Protocol driver
- [Google Gemini](https://ai.google.dev/): Natural language processing

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

Apache 2.0

