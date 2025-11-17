'use client'

import { CheckCircle2, XCircle, Clock, Zap, Gauge, Eye } from 'lucide-react'

interface MetricsCardsProps {
  summary: {
    total_steps: number
    passed_steps: number
    failed_steps: number
    success_rate: number
    total_duration: number
  }
  performance?: {
    page_load_time: number
    first_contentful_paint: number
    largest_contentful_paint: number
    time_to_interactive: number
    total_blocking_time: number
    cumulative_layout_shift: number
    network_requests: number
    failed_requests: number
  }
  accessibility?: {
    score: number
    violations: Array<unknown>
    warnings: Array<unknown>
    aria_labels: number
    keyboard_navigable: boolean
  }
}

export function MetricsCards({ summary, performance, accessibility }: MetricsCardsProps) {
  // Convert nanoseconds to milliseconds (Go's time.Duration is in nanoseconds when JSON marshaled)
  const formatDuration = (nanoseconds: number) => {
    const ms = nanoseconds / 1e6 // Convert nanoseconds to milliseconds
    if (ms < 1000) return `${ms.toFixed(0)}ms`
    return `${(ms / 1000).toFixed(2)}s`
  }

  return (
    <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-4">
      {/* Test Summary */}
      <div className="bg-white rounded-lg border border-slate-200 p-6">
        <div className="flex items-center justify-between mb-2">
          <div className="text-sm font-medium text-slate-600">Test Steps</div>
          <CheckCircle2 className="h-4 w-4 text-emerald-600" />
        </div>
        <div className="text-2xl font-bold text-slate-900 mb-1">
          {summary.passed_steps}/{summary.total_steps}
        </div>
        <div className="text-xs text-slate-500">
          {summary.failed_steps > 0 && (
            <span className="text-red-600">{summary.failed_steps} failed</span>
          )}
          {summary.failed_steps === 0 && <span className="text-emerald-600">All passed</span>}
        </div>
      </div>

      {/* Duration */}
      <div className="bg-white rounded-lg border border-slate-200 p-6">
        <div className="flex items-center justify-between mb-2">
          <div className="text-sm font-medium text-slate-600">Total Duration</div>
          <Clock className="h-4 w-4 text-slate-600" />
        </div>
        <div className="text-2xl font-bold text-slate-900">
          {formatDuration(summary.total_duration)}
        </div>
        <div className="text-xs text-slate-500 mt-1">
          {summary.total_steps} steps executed
        </div>
      </div>

      {/* Performance */}
      {performance && (
        <div className="bg-white rounded-lg border border-slate-200 p-6">
          <div className="flex items-center justify-between mb-2">
            <div className="text-sm font-medium text-slate-600">Page Load</div>
            <Zap className="h-4 w-4 text-blue-600" />
          </div>
          <div className="text-2xl font-bold text-slate-900">
            {formatDuration(performance.page_load_time)}
          </div>
          <div className="text-xs text-slate-500 mt-1">
            {performance.network_requests} requests
          </div>
        </div>
      )}

      {/* Accessibility */}
      {accessibility && (
        <div className="bg-white rounded-lg border border-slate-200 p-6">
          <div className="flex items-center justify-between mb-2">
            <div className="text-sm font-medium text-slate-600">Accessibility</div>
            <Eye className="h-4 w-4 text-purple-600" />
          </div>
          <div className="text-2xl font-bold text-slate-900">
            {accessibility.score.toFixed(0)}%
          </div>
          <div className="text-xs text-slate-500 mt-1">
            {accessibility.violations.length} violations
          </div>
        </div>
      )}
    </div>
  )
}

