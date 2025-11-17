'use client'

import { useState } from 'react'
import { CheckCircle2, XCircle, Clock, Navigation, MousePointer, Type, Search, Image, X } from 'lucide-react'
import { format } from 'date-fns'

interface Step {
  step_id: string
  success: boolean
  error?: string
  duration: number
  screenshot?: string
  timestamp: string
}

interface TestPlan {
  name: string
  url: string
}

interface StepsTimelineProps {
  steps: Step[]
  testPlan: {
    name: string
    url: string
    steps?: Array<{
      id: string
      type: string
      description: string
      selector?: string
      value?: string
    }>
  }
}

const getStepIcon = (type: string) => {
  switch (type?.toLowerCase()) {
    case 'navigate':
      return Navigation
    case 'click':
      return MousePointer
    case 'type':
      return Type
    case 'assert':
      return Search
    default:
      return CheckCircle2
  }
}

export function StepsTimeline({ steps, testPlan }: StepsTimelineProps) {
  const [expandedScreenshot, setExpandedScreenshot] = useState<string | null>(null)

  // Convert nanoseconds to milliseconds (Go's time.Duration is in nanoseconds when JSON marshaled)
  const formatDuration = (nanoseconds: number) => {
    const ms = nanoseconds / 1e6 // Convert nanoseconds to milliseconds
    if (ms < 1000) return `${ms.toFixed(0)}ms`
    return `${(ms / 1000).toFixed(2)}s`
  }

  const getScreenshotSrc = (screenshot?: string) => {
    if (!screenshot) return null
    // If it's already a data URL, return as is
    if (screenshot.startsWith('data:')) return screenshot
    // Otherwise, assume it's base64 and create data URL
    return `data:image/png;base64,${screenshot}`
  }

  return (
    <div className="bg-white rounded-lg border border-slate-200 p-6">
      <h2 className="text-lg font-semibold text-slate-900 mb-6">Test Steps</h2>
      <div className="space-y-4">
        {steps.map((step, index) => {
          const Icon = step.success ? CheckCircle2 : XCircle
          const iconColor = step.success ? 'text-emerald-600' : 'text-red-600'
          const bgColor = step.success ? 'bg-emerald-50' : 'bg-red-50'
          
          // Find corresponding step from test plan
          const stepNum = step.step_id.replace('step-', '')
          const planStep = testPlan.steps?.find(s => s.id === step.step_id || s.id === stepNum)
          const stepDescription = planStep?.description || `Step ${stepNum}`
          const stepType = planStep?.type || 'unknown'

          return (
            <div key={step.step_id} className="flex gap-4">
              {/* Timeline line */}
              <div className="flex flex-col items-center">
                <div className={`w-10 h-10 rounded-full ${bgColor} flex items-center justify-center border-2 border-white shadow-sm`}>
                  <Icon className={`h-5 w-5 ${iconColor}`} />
                </div>
                {index < steps.length - 1 && (
                  <div className="w-0.5 h-full bg-slate-200 mt-2" />
                )}
              </div>

              {/* Step content */}
              <div className="flex-1 pb-6">
                <div className="flex items-start justify-between mb-2">
                  <div className="flex-1">
                    <div className="flex items-center gap-2 mb-1">
                      <span className="text-sm font-semibold text-slate-900">
                        {step.step_id.replace('step-', 'Step ')}
                      </span>
                      <span className="text-xs px-2 py-0.5 rounded bg-slate-100 text-slate-600 uppercase">
                        {stepType}
                      </span>
                      <span className={`text-xs px-2 py-0.5 rounded-full ${
                        step.success 
                          ? 'bg-emerald-100 text-emerald-700' 
                          : 'bg-red-100 text-red-700'
                      }`}>
                        {step.success ? 'Passed' : 'Failed'}
                      </span>
                    </div>
                    <p className="text-sm text-slate-700 mt-1">{stepDescription}</p>
                    {planStep?.selector && (
                      <div className="text-xs text-slate-500 mt-1 font-mono bg-slate-50 px-2 py-1 rounded inline-block">
                        {planStep.selector}
                      </div>
                    )}
                    {step.error && (
                      <div className="text-sm text-red-600 mt-2 bg-red-50 p-2 rounded border border-red-200">
                        <strong>Error:</strong> {step.error}
                      </div>
                    )}
                    {step.screenshot && (
                      <div className="mt-3">
                        <button
                          onClick={() => setExpandedScreenshot(getScreenshotSrc(step.screenshot) || null)}
                          className="flex items-center gap-2 text-xs text-blue-600 hover:text-blue-700 transition-colors mb-2"
                        >
                          <Image className="h-3.5 w-3.5" />
                          <span>View Screenshot</span>
                        </button>
                        <div className="rounded-lg border border-slate-200 overflow-hidden max-w-md">
                          <img
                            src={getScreenshotSrc(step.screenshot) || ''}
                            alt={`Screenshot for ${step.step_id}`}
                            className="w-full h-auto cursor-pointer hover:opacity-90 transition-opacity"
                            onClick={() => setExpandedScreenshot(getScreenshotSrc(step.screenshot) || null)}
                          />
                        </div>
                      </div>
                    )}
                  </div>
                  <div className="flex flex-col items-end gap-1 ml-4">
                    <div className="flex items-center gap-1.5 text-xs text-slate-500">
                      <Clock className="h-3 w-3" />
                      <span>{formatDuration(step.duration)}</span>
                    </div>
                    <div className="text-xs text-slate-400">
                      {format(new Date(step.timestamp), 'HH:mm:ss.SSS')}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )
        })}
      </div>

      {/* Screenshot Modal */}
      {expandedScreenshot && (
        <div
          className="fixed inset-0 bg-black/80 z-50 flex items-center justify-center p-4"
          onClick={() => setExpandedScreenshot(null)}
        >
          <div className="relative max-w-7xl max-h-full">
            <button
              onClick={() => setExpandedScreenshot(null)}
              className="absolute -top-10 right-0 text-white hover:text-slate-300 transition-colors"
            >
              <X className="h-6 w-6" />
            </button>
            <img
              src={expandedScreenshot}
              alt="Expanded screenshot"
              className="max-w-full max-h-[90vh] rounded-lg shadow-2xl"
              onClick={(e) => e.stopPropagation()}
            />
          </div>
        </div>
      )}
    </div>
  )
}

