# QA Agent Web Dashboard

Modern Next.js frontend for viewing test execution reports.

## Setup

1. Install dependencies:
```bash
cd web
npm install
```

2. Start the development server:
```bash
npm run dev
```

3. Make sure the Go backend server is running on port 8080:
```bash
go run cmd/qaagent/main.go -serve -port 8080
```

4. Open [http://localhost:3000](http://localhost:3000) in your browser

## Features

- 🎨 Modern, polished SaaS-style UI with subtle colors
- 📊 Beautiful charts and visualizations using Recharts
- 📱 Responsive design
- ⚡ Fast and performant with Next.js 14
- 🎯 Real-time data from Go backend API

## Tech Stack

- Next.js 14 (App Router)
- TypeScript
- Tailwind CSS
- Recharts for data visualization
- Lucide React for icons

