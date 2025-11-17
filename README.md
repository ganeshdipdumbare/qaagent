# QA Agent - Multi-Agent Testing System 🚀

A world-class multi-agent QA testing system built with [Google ADK-Go](https://github.com/google/adk-go) that interprets natural language test instructions, executes web tests using Chromedp, and generates beautiful modern reports with a Next.js dashboard.

## ✨ Features

- **🧠 Natural Language Test Instructions**: Describe tests in plain English - no coding required!
- **🤖 Multi-Agent Architecture**: Specialized AI agents for interpretation, navigation, execution, and reporting
- **📸 Advanced Testing Capabilities**: 
  - Screenshots at each step
  - Visual diffing for regression testing
  - Performance metrics (Core Web Vitals)
  - Accessibility testing (WCAG compliance)
- **🎨 Modern Next.js Dashboard**: Beautiful SaaS-style interface with:
  - Real-time report viewing
  - Interactive charts and visualizations
  - Step-by-step timeline with screenshots
  - Performance and accessibility insights
  - Responsive design
- **🌐 Browser Automation**: Powered by Chromedp for reliable headless web testing
- **📊 JSON API**: RESTful API for programmatic access to test reports

## 🚀 Quick Start

### Prerequisites

- Go 1.25+ installed
- Google API Key for Gemini (get one at [Google AI Studio](https://makersuite.google.com/app/apikey))
- Chrome or Chromium browser installed
- Node.js 18+ and pnpm (for frontend)

### Installation

1. **Clone the repository**:
   ```bash
   git clone https://github.com/ganeshdipdumbare/qaagent.git
   cd qaagent
   ```

2. **Install Go dependencies**:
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
   ```

4. **Install frontend dependencies**:
   ```bash
   cd web
   pnpm install
   cd ..
   ```

### Usage

#### 1. Start the Backend Server

```bash
# Start the API server (keeps running)
go run ./cmd/qaagent -serve -port 8080
```

**Important**: Use `./cmd/qaagent` (with `./`) instead of `cmd/qaagent/main.go` because the package has multiple files.

The backend will:
- Load existing JSON reports from the `reports/` directory
- Store new reports in memory
- Serve API endpoints at `http://localhost:8080/api/reports`

#### 2. Start the Frontend Dashboard

In a new terminal:

```bash
cd web
pnpm dev
```

The dashboard will be available at `http://localhost:3000`

#### 3. Run Tests

You can run tests while the server is running - new reports are automatically picked up:

```bash
# From a test file
go run ./cmd/qaagent -test-file examples/test-auth-flow.txt

# With inline test
go run ./cmd/qaagent \
  -url https://the-internet.herokuapp.com/ \
  -test "Click on the 'Form Authentication' link and verify the login form appears"
```

#### 4. View Reports

Simply refresh your browser at `http://localhost:3000` to see new reports. The server automatically reloads reports from disk on each API request.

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
TEST: Navigate to the Form Authentication page, enter username "tomsmith" and password "SuperSecretPassword!", click the login button, and verify that the success message "You logged into a secure area!" is displayed on the page.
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
- **📊 Report Generator Agent**: Creates comprehensive reports with metrics and visualizations

### Components

- **Browser Layer** (`internal/browser/`): Chromedp wrapper for browser automation
- **Metrics Collection** (`internal/metrics/`): Performance, accessibility, and visual diffing
- **Report Generation** (`internal/report/`): JSON report generation (HTML templates available for legacy)
- **Test Execution** (`internal/test/`): Test plan execution and validation
- **API Server** (`cmd/qaagent/server.go`): RESTful API endpoints for report access
- **Frontend** (`web/`): Next.js dashboard with modern UI

## 📊 Dashboard Features

The Next.js dashboard provides:

### Home Page (`/`)
- Summary statistics (success rate, total reports, steps, average duration)
- List of all test reports with:
  - Success/failure status badges
  - Progress bars showing step completion
  - Pass/fail counts
  - Duration and timestamps
  - Quick navigation to detailed reports

### Report Detail Page (`/reports/[id]`)
- **Summary Metrics Cards**: Test steps, duration, performance, accessibility
- **Step-by-Step Timeline**: Visual timeline with:
  - Step descriptions from test plan
  - Success/failure indicators
  - Duration for each step
  - Screenshots (click to expand)
  - Error messages for failed steps
- **Performance Charts**: Interactive charts showing:
  - Page Load Time
  - First Contentful Paint (FCP)
  - Largest Contentful Paint (LCP)
  - Time to Interactive (TTI)
- **Accessibility Report**: 
  - Accessibility score
  - Violations and warnings
  - ARIA labels count
  - Keyboard navigability status

## 🔌 API Endpoints

The backend provides RESTful API endpoints:

### `GET /api/reports`
Returns a list of all reports with summaries.

**Response**:
```json
[
  {
    "id": "exec-1234567890",
    "name": "Form Authentication Login Test",
    "generatedAt": "2025-11-17T18:57:30Z",
    "success": true,
    "totalSteps": 5,
    "passedSteps": 5,
    "failedSteps": 0,
    "duration": 8516
  }
]
```

### `GET /api/reports/{id}`
Returns detailed report data for a specific report ID.

**Response**: Full `ReportData` object with execution details, metrics, and screenshots.

## 🔧 Configuration

### Environment Variables

- `GOOGLE_API_KEY` (required): Your Google Gemini API key
- `BROWSER_HEADLESS` (optional): Set to `false` to see browser (default: `true`)
- `BROWSER_TIMEOUT` (optional): Browser timeout in seconds (default: `30`)

### Frontend Configuration

Create a `.env.local` file in the `web/` directory (optional):
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## 📦 Dependencies

### Backend
- [Google ADK-Go](https://github.com/google/adk-go): Multi-agent framework
- [Chromedp](https://github.com/chromedp/chromedp): Chrome DevTools Protocol driver
- [Google Gemini](https://ai.google.dev/): Natural language processing

### Frontend
- [Next.js 14](https://nextjs.org/): React framework with App Router
- [TypeScript](https://www.typescriptlang.org/): Type safety
- [Tailwind CSS](https://tailwindcss.com/): Utility-first CSS
- [Recharts](https://recharts.org/): Data visualization
- [Lucide React](https://lucide.dev/): Icon library
- [date-fns](https://date-fns.org/): Date formatting

## 🛠️ Development

### Building

```bash
# Build Go binary
go build -o bin/qaagent ./cmd/qaagent

# Build frontend
cd web
pnpm build
```

### Running in Development

1. **Backend** (Terminal 1):
   ```bash
   go run ./cmd/qaagent -serve -port 8080
   ```

2. **Frontend** (Terminal 2):
   ```bash
   cd web
   pnpm dev
   ```

3. **Run Tests** (Terminal 3):
   ```bash
   go run ./cmd/qaagent -test-file examples/test-auth-flow.txt
   ```

### Project Structure

```
qaagent/
├── cmd/qaagent/          # Main application and server
│   ├── main.go          # CLI entry point
│   └── server.go        # API server
├── internal/
│   ├── agent/           # AI agents (interpreter, executor, reporter)
│   ├── browser/         # Browser automation layer
│   ├── config/          # Configuration management
│   ├── metrics/         # Performance and accessibility metrics
│   ├── report/          # Report generation
│   └── test/            # Test execution
├── pkg/types/           # Shared type definitions
├── web/                  # Next.js frontend
│   ├── app/             # Next.js app router pages
│   ├── components/      # React components
│   └── package.json     # Frontend dependencies
├── examples/            # Example test files
└── reports/             # Generated reports (JSON)

```

## 🐛 Troubleshooting

### "undefined: startWebServer" error
- **Cause**: Running `go run cmd/qaagent/main.go` instead of `go run ./cmd/qaagent`
- **Fix**: Use `./cmd/qaagent` to compile all files in the package

### Frontend shows "No reports found"
- **Cause**: Backend server not running or no tests executed yet
- **Fix**: 
  1. Start backend: `go run ./cmd/qaagent -serve -port 8080`
  2. Run a test: `go run ./cmd/qaagent -test-file examples/test-auth-flow.txt`
  3. Refresh the frontend

### JSON parsing errors
- **Cause**: Backend returning HTML instead of JSON
- **Fix**: Make sure backend is running and accessible at `http://localhost:8080/api/reports`

### Reports not appearing after running tests
- **Cause**: Backend server not running or reports directory not accessible
- **Fix**: The server automatically reloads reports from disk on each API request. Make sure:
  1. Backend server is running
  2. JSON files are being saved to `reports/` directory
  3. Refresh the frontend

## 📄 License

Apache 2.0

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 🔗 Links

- **GitHub Repository**: https://github.com/ganeshdipdumbare/qaagent
- **Google ADK-Go**: https://github.com/google/adk-go
