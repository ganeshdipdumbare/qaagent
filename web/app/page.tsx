import Link from 'next/link'
import { format } from 'date-fns'
import { CheckCircle2, XCircle, Clock, ExternalLink, TrendingUp, Activity, Zap } from 'lucide-react'

interface Report {
  id: string
  name: string
  generatedAt: string
  success: boolean
  totalSteps: number
  passedSteps: number
  failedSteps: number
  duration: number
}

async function getReports(): Promise<Report[]> {
  try {
    // Use absolute URL for server-side rendering
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'
    const res = await fetch(`${apiUrl}/api/reports`, {
      cache: 'no-store',
    })
    
    if (!res.ok) {
      console.error(`API returned ${res.status}: ${res.statusText}`)
      return []
    }
    
    // Check if response is JSON
    const contentType = res.headers.get('content-type')
    if (!contentType || !contentType.includes('application/json')) {
      // Clone response to read text without consuming the body
      const clonedRes = res.clone()
      const text = await clonedRes.text()
      console.error('Expected JSON but got:', text.substring(0, 200))
      return []
    }
    
    return res.json()
  } catch (error) {
    console.error('Failed to fetch reports:', error)
    // If it's a connection error, return empty array (backend might not be running)
    if (error instanceof Error && (error.message.includes('fetch') || error.message.includes('ECONNREFUSED'))) {
      console.warn('Backend API not reachable. Make sure the Go server is running on port 8080')
    }
    return []
  }
}

export default async function Home() {
  const reports = await getReports()

  // Calculate summary statistics
  const totalReports = reports.length
  const passedReports = reports.filter(r => r.success).length
  const totalSteps = reports.reduce((sum, r) => sum + r.totalSteps, 0)
  const totalPassedSteps = reports.reduce((sum, r) => sum + r.passedSteps, 0)
  const totalDuration = reports.reduce((sum, r) => sum + r.duration, 0)
  const successRate = totalReports > 0 ? (passedReports / totalReports) * 100 : 0

  const formatDuration = (ms: number) => {
    if (ms < 1000) return `${ms.toFixed(0)}ms`
    return `${(ms / 1000).toFixed(2)}s`
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-white to-slate-50">
      <div className="container mx-auto px-4 py-8 max-w-7xl">
        {/* Header */}
        <div className="mb-8">
          <div className="flex items-center justify-between mb-4">
            <div>
              <h1 className="text-4xl font-bold text-slate-900 mb-2">
                Test Reports
              </h1>
              <p className="text-slate-600 text-lg">
                View and analyze your test execution results
              </p>
            </div>
            {totalReports > 0 && (
              <div className="hidden md:flex items-center gap-2 px-4 py-2 bg-white rounded-lg border border-slate-200 shadow-sm">
                <Activity className="h-5 w-5 text-blue-600" />
                <div className="text-right">
                  <div className="text-2xl font-bold text-slate-900">{totalReports}</div>
                  <div className="text-xs text-slate-500">Total Reports</div>
                </div>
              </div>
            )}
          </div>

          {/* Summary Stats */}
          {totalReports > 0 && (
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
              <div className="bg-white rounded-xl border border-slate-200 p-4 shadow-sm">
                <div className="flex items-center gap-2 mb-2">
                  <div className={`p-2 rounded-lg ${
                    successRate === 100 ? 'bg-emerald-100' : successRate >= 80 ? 'bg-blue-100' : 'bg-orange-100'
                  }`}>
                    <TrendingUp className={`h-4 w-4 ${
                      successRate === 100 ? 'text-emerald-600' : successRate >= 80 ? 'text-blue-600' : 'text-orange-600'
                    }`} />
                  </div>
                  <div className="flex-1">
                    <div className="text-xs text-slate-500">Success Rate</div>
                    <div className="text-xl font-bold text-slate-900">{successRate.toFixed(1)}%</div>
                  </div>
                </div>
              </div>

              <div className="bg-white rounded-xl border border-slate-200 p-4 shadow-sm">
                <div className="flex items-center gap-2 mb-2">
                  <div className="p-2 rounded-lg bg-emerald-100">
                    <CheckCircle2 className="h-4 w-4 text-emerald-600" />
                  </div>
                  <div className="flex-1">
                    <div className="text-xs text-slate-500">Passed</div>
                    <div className="text-xl font-bold text-emerald-600">{passedReports}</div>
                  </div>
                </div>
              </div>

              <div className="bg-white rounded-xl border border-slate-200 p-4 shadow-sm">
                <div className="flex items-center gap-2 mb-2">
                  <div className="p-2 rounded-lg bg-blue-100">
                    <Activity className="h-4 w-4 text-blue-600" />
                  </div>
                  <div className="flex-1">
                    <div className="text-xs text-slate-500">Total Steps</div>
                    <div className="text-xl font-bold text-slate-900">{totalSteps}</div>
                  </div>
                </div>
              </div>

              <div className="bg-white rounded-xl border border-slate-200 p-4 shadow-sm">
                <div className="flex items-center gap-2 mb-2">
                  <div className="p-2 rounded-lg bg-purple-100">
                    <Zap className="h-4 w-4 text-purple-600" />
                  </div>
                  <div className="flex-1">
                    <div className="text-xs text-slate-500">Avg Duration</div>
                    <div className="text-xl font-bold text-slate-900">
                      {formatDuration(totalDuration / totalReports)}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Reports List */}
        {reports.length === 0 ? (
          <div className="bg-white rounded-xl border border-slate-200 p-16 text-center shadow-sm">
            <div className="max-w-md mx-auto">
              <div className="w-16 h-16 bg-slate-100 rounded-full flex items-center justify-center mx-auto mb-4">
                <Activity className="h-8 w-8 text-slate-400" />
              </div>
              <h3 className="text-xl font-semibold text-slate-900 mb-2">
                No reports found
              </h3>
              <p className="text-slate-600 mb-6">
                Get started by running your first test to generate a report.
              </p>
              <div className="bg-slate-50 rounded-lg p-4 text-left">
                <p className="text-sm font-medium text-slate-900 mb-2">Quick Start:</p>
                <ol className="text-sm text-slate-600 space-y-1 list-decimal list-inside">
                  <li>Start the backend server:
                    <code className="block mt-1 bg-white px-3 py-2 rounded border border-slate-200 font-mono text-xs">
                      go run ./cmd/qaagent -serve -port 8080
                    </code>
                  </li>
                  <li className="mt-3">Run a test:
                    <code className="block mt-1 bg-white px-3 py-2 rounded border border-slate-200 font-mono text-xs">
                      go run ./cmd/qaagent -test-file examples/test-auth-flow.txt
                    </code>
                  </li>
                </ol>
              </div>
            </div>
          </div>
        ) : (
          <div className="grid gap-4">
            {reports.map((report) => {
              const successRate = report.totalSteps > 0 
                ? (report.passedSteps / report.totalSteps) * 100 
                : 0

              return (
                <Link
                  key={report.id}
                  href={`/reports/${report.id}`}
                  className="bg-white rounded-xl border border-slate-200 p-6 hover:border-blue-300 hover:shadow-lg transition-all duration-200 group"
                >
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex-1 min-w-0">
                      <div className="flex items-start gap-4 mb-4">
                        <div className={`flex-shrink-0 w-12 h-12 rounded-xl flex items-center justify-center ${
                          report.success 
                            ? 'bg-emerald-50 border-2 border-emerald-200' 
                            : 'bg-red-50 border-2 border-red-200'
                        }`}>
                          {report.success ? (
                            <CheckCircle2 className="h-6 w-6 text-emerald-600" />
                          ) : (
                            <XCircle className="h-6 w-6 text-red-600" />
                          )}
                        </div>
                        <div className="flex-1 min-w-0">
                          <h2 className="text-xl font-semibold text-slate-900 group-hover:text-blue-600 transition-colors mb-1 truncate">
                            {report.name}
                          </h2>
                          <div className="flex items-center gap-3 text-sm text-slate-500">
                            <div className="flex items-center gap-1.5">
                              <Clock className="h-3.5 w-3.5" />
                              <span>{format(new Date(report.generatedAt), 'MMM d, yyyy h:mm a')}</span>
                            </div>
                          </div>
                        </div>
                        <div className="flex-shrink-0">
                          <div className={`px-3 py-1 rounded-full text-xs font-semibold ${
                            report.success
                              ? 'bg-emerald-100 text-emerald-700'
                              : 'bg-red-100 text-red-700'
                          }`}>
                            {report.success ? 'PASSED' : 'FAILED'}
                          </div>
                        </div>
                      </div>

                      <div className="ml-16 space-y-3">
                        {/* Progress Bar */}
                        <div>
                          <div className="flex items-center justify-between text-xs text-slate-600 mb-1.5">
                            <span>Test Steps</span>
                            <span className="font-semibold">{successRate.toFixed(0)}%</span>
                          </div>
                          <div className="h-2 bg-slate-100 rounded-full overflow-hidden">
                            <div
                              className={`h-full transition-all duration-300 ${
                                report.success ? 'bg-emerald-500' : 'bg-red-500'
                              }`}
                              style={{ width: `${successRate}%` }}
                            />
                          </div>
                        </div>

                        {/* Stats */}
                        <div className="flex items-center gap-6 text-sm">
                          <div className="flex items-center gap-2">
                            <span className="text-emerald-600 font-semibold">
                              {report.passedSteps}
                            </span>
                            <span className="text-slate-500">passed</span>
                          </div>
                          {report.failedSteps > 0 && (
                            <div className="flex items-center gap-2">
                              <span className="text-red-600 font-semibold">
                                {report.failedSteps}
                              </span>
                              <span className="text-slate-500">failed</span>
                            </div>
                          )}
                          <div className="flex items-center gap-2">
                            <span className="text-slate-600 font-semibold">
                              {formatDuration(report.duration)}
                            </span>
                            <span className="text-slate-500">duration</span>
                          </div>
                        </div>
                      </div>
                    </div>
                    <div className="flex-shrink-0">
                      <div className="w-10 h-10 rounded-lg bg-slate-50 group-hover:bg-blue-50 flex items-center justify-center transition-colors">
                        <ExternalLink className="h-5 w-5 text-slate-400 group-hover:text-blue-600 transition-colors" />
                      </div>
                    </div>
                  </div>
                </Link>
              )
            })}
          </div>
        )}
      </div>
    </div>
  )
}

