'use client'

import { useState } from 'react'
import { Image, X } from 'lucide-react'

interface Screenshot {
  step_id: string
  screenshot: string
  description?: string
}

interface ScreenshotGalleryProps {
  screenshots: Screenshot[]
}

export function ScreenshotGallery({ screenshots }: ScreenshotGalleryProps) {
  const [expandedScreenshot, setExpandedScreenshot] = useState<string | null>(null)
  const [expandedDescription, setExpandedDescription] = useState<string>('')

  if (screenshots.length === 0) {
    return null
  }

  const getScreenshotSrc = (screenshot: string) => {
    if (screenshot.startsWith('data:')) return screenshot
    return `data:image/png;base64,${screenshot}`
  }

  const handleScreenshotClick = (screenshot: string, description?: string) => {
    setExpandedScreenshot(getScreenshotSrc(screenshot))
    setExpandedDescription(description || '')
  }

  return (
    <>
      <div className="bg-white rounded-lg border border-slate-200 p-6">
        <div className="flex items-center gap-2 mb-4">
          <Image className="h-5 w-5 text-slate-600" />
          <h2 className="text-lg font-semibold text-slate-900">Screenshots</h2>
          <span className="text-sm text-slate-500">({screenshots.length})</span>
        </div>
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
          {screenshots.map((item, index) => (
            <div
              key={item.step_id}
              className="group relative rounded-lg border border-slate-200 overflow-hidden cursor-pointer hover:border-blue-300 hover:shadow-md transition-all"
              onClick={() => handleScreenshotClick(item.screenshot, item.description)}
            >
              <div className="aspect-video bg-slate-100 relative">
                <img
                  src={getScreenshotSrc(item.screenshot)}
                  alt={item.description || `Screenshot ${index + 1}`}
                  className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-200"
                />
                <div className="absolute inset-0 bg-black/0 group-hover:bg-black/10 transition-colors flex items-center justify-center">
                  <Image className="h-6 w-6 text-white opacity-0 group-hover:opacity-100 transition-opacity" />
                </div>
              </div>
              <div className="p-2 bg-white">
                <div className="text-xs font-medium text-slate-900 truncate">
                  {item.step_id.replace('step-', 'Step ')}
                </div>
                {item.description && (
                  <div className="text-xs text-slate-500 truncate mt-0.5">
                    {item.description}
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Screenshot Modal */}
      {expandedScreenshot && (
        <div
          className="fixed inset-0 bg-black/90 z-50 flex items-center justify-center p-4"
          onClick={() => setExpandedScreenshot(null)}
        >
          <div className="relative max-w-7xl max-h-full">
            <button
              onClick={() => setExpandedScreenshot(null)}
              className="absolute -top-12 right-0 text-white hover:text-slate-300 transition-colors p-2"
              aria-label="Close"
            >
              <X className="h-6 w-6" />
            </button>
            {expandedDescription && (
              <div className="absolute -top-12 left-0 text-white text-sm max-w-2xl">
                {expandedDescription}
              </div>
            )}
            <img
              src={expandedScreenshot}
              alt="Expanded screenshot"
              className="max-w-full max-h-[90vh] rounded-lg shadow-2xl"
              onClick={(e) => e.stopPropagation()}
            />
          </div>
        </div>
      )}
    </>
  )
}

