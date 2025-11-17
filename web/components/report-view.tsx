'use client'

import { AlertCircle, CheckCircle2, AlertTriangle } from 'lucide-react'

interface ReportViewProps {
  accessibility: {
    score: number
    violations: Array<{
      rule: string
      severity: string
      element: string
      description: string
    }>
    warnings: Array<{
      rule: string
      element: string
      description: string
    }>
    aria_labels: number
    keyboard_navigable: boolean
  }
}

export function ReportView({ accessibility }: ReportViewProps) {
  const getSeverityColor = (severity: string) => {
    switch (severity.toLowerCase()) {
      case 'error':
      case 'critical':
        return 'bg-red-50 border-red-200 text-red-800'
      case 'warning':
        return 'bg-yellow-50 border-yellow-200 text-yellow-800'
      default:
        return 'bg-blue-50 border-blue-200 text-blue-800'
    }
  }

  const getSeverityIcon = (severity: string) => {
    switch (severity.toLowerCase()) {
      case 'error':
      case 'critical':
        return <AlertCircle className="h-4 w-4" />
      case 'warning':
        return <AlertTriangle className="h-4 w-4" />
      default:
        return <CheckCircle2 className="h-4 w-4" />
    }
  }

  return (
    <div className="bg-white rounded-lg border border-slate-200 p-6">
      <h2 className="text-lg font-semibold text-slate-900 mb-6">Accessibility Report</h2>
      
      {/* Score */}
      <div className="mb-6 p-4 bg-gradient-to-r from-purple-50 to-blue-50 rounded-lg border border-purple-200">
        <div className="flex items-center justify-between">
          <div>
            <div className="text-sm text-slate-600 mb-1">Accessibility Score</div>
            <div className="text-3xl font-bold text-slate-900">
              {accessibility.score.toFixed(0)}%
            </div>
          </div>
          <div className="text-right">
            <div className="text-sm text-slate-600 mb-1">ARIA Labels</div>
            <div className="text-2xl font-semibold text-slate-900">
              {accessibility.aria_labels}
            </div>
          </div>
        </div>
        {accessibility.keyboard_navigable && (
          <div className="mt-3 flex items-center gap-2 text-sm text-emerald-700">
            <CheckCircle2 className="h-4 w-4" />
            <span>Keyboard navigable</span>
          </div>
        )}
      </div>

      {/* Violations */}
      {accessibility.violations.length > 0 && (
        <div className="mb-6">
          <h3 className="text-sm font-semibold text-slate-900 mb-3">
            Violations ({accessibility.violations.length})
          </h3>
          <div className="space-y-2">
            {accessibility.violations.map((violation, index) => (
              <div
                key={index}
                className={`p-3 rounded-lg border ${getSeverityColor(violation.severity)}`}
              >
                <div className="flex items-start gap-2 mb-1">
                  {getSeverityIcon(violation.severity)}
                  <div className="flex-1">
                    <div className="font-medium text-sm">{violation.rule}</div>
                    <div className="text-xs mt-1 opacity-90">{violation.description}</div>
                    {violation.element && (
                      <div className="text-xs mt-1 font-mono bg-white/50 px-2 py-1 rounded">
                        {violation.element}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Warnings */}
      {accessibility.warnings.length > 0 && (
        <div>
          <h3 className="text-sm font-semibold text-slate-900 mb-3">
            Warnings ({accessibility.warnings.length})
          </h3>
          <div className="space-y-2">
            {accessibility.warnings.map((warning, index) => (
              <div
                key={index}
                className="p-3 rounded-lg border bg-yellow-50 border-yellow-200 text-yellow-800"
              >
                <div className="flex items-start gap-2">
                  <AlertTriangle className="h-4 w-4 mt-0.5" />
                  <div className="flex-1">
                    <div className="font-medium text-sm">{warning.rule}</div>
                    <div className="text-xs mt-1 opacity-90">{warning.description}</div>
                    {warning.element && (
                      <div className="text-xs mt-1 font-mono bg-white/50 px-2 py-1 rounded">
                        {warning.element}
                      </div>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {accessibility.violations.length === 0 && accessibility.warnings.length === 0 && (
        <div className="text-center py-8 text-slate-500">
          <CheckCircle2 className="h-12 w-12 text-emerald-600 mx-auto mb-3" />
          <p>No accessibility issues found!</p>
        </div>
      )}
    </div>
  )
}

