'use client'

import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Cell } from 'recharts'

interface PerformanceChartProps {
  performance: {
    page_load_time: number
    first_contentful_paint: number
    largest_contentful_paint: number
    time_to_interactive: number
    total_blocking_time: number
    cumulative_layout_shift: number
    network_requests: number
    failed_requests: number
  }
}

export function PerformanceChart({ performance }: PerformanceChartProps) {
  // Convert nanoseconds to milliseconds (Go's time.Duration is in nanoseconds when JSON marshaled)
  const formatValue = (nanoseconds: number) => {
    const ms = nanoseconds / 1e6 // Convert nanoseconds to milliseconds
    if (ms < 1000) return `${ms.toFixed(0)}ms`
    return `${(ms / 1000).toFixed(2)}s`
  }

  const data = [
    {
      name: 'Page Load',
      value: performance.page_load_time / 1e6, // Convert to milliseconds for display
      color: '#3b82f6',
    },
    {
      name: 'FCP',
      value: performance.first_contentful_paint / 1e6,
      color: '#8b5cf6',
    },
    {
      name: 'LCP',
      value: performance.largest_contentful_paint / 1e6,
      color: '#06b6d4',
    },
    {
      name: 'TTI',
      value: performance.time_to_interactive / 1e6,
      color: '#10b981',
    },
  ]

  return (
    <div className="bg-white rounded-lg border border-slate-200 p-6">
      <h2 className="text-lg font-semibold text-slate-900 mb-6">Performance Metrics</h2>
      <ResponsiveContainer width="100%" height={300}>
        <BarChart data={data} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="#e2e8f0" />
          <XAxis 
            dataKey="name" 
            stroke="#64748b"
            fontSize={12}
            tickLine={false}
          />
          <YAxis 
            stroke="#64748b"
            fontSize={12}
            tickLine={false}
            tickFormatter={(value: number) => {
              const ms = value // Value is already in milliseconds
              if (ms < 1000) return `${ms.toFixed(0)}ms`
              return `${(ms / 1000).toFixed(2)}s`
            }}
          />
          <Tooltip
            contentStyle={{
              backgroundColor: 'white',
              border: '1px solid #e2e8f0',
              borderRadius: '6px',
              padding: '8px 12px',
            }}
            formatter={(value: number) => {
              const ms = value // Value is already in milliseconds
              if (ms < 1000) return `${ms.toFixed(0)}ms`
              return `${(ms / 1000).toFixed(2)}s`
            }}
          />
          <Bar dataKey="value" radius={[4, 4, 0, 0]}>
            {data.map((entry, index) => (
              <Cell key={`cell-${index}`} fill={entry.color} />
            ))}
          </Bar>
        </BarChart>
      </ResponsiveContainer>
      <div className="mt-4 grid grid-cols-2 gap-4 text-sm">
        <div>
          <div className="text-slate-600">Network Requests</div>
          <div className="text-lg font-semibold text-slate-900">
            {performance.network_requests}
          </div>
        </div>
        <div>
          <div className="text-slate-600">Failed Requests</div>
          <div className={`text-lg font-semibold ${
            performance.failed_requests > 0 ? 'text-red-600' : 'text-emerald-600'
          }`}>
            {performance.failed_requests}
          </div>
        </div>
      </div>
    </div>
  )
}

