package metrics

import (
	"context"
	"fmt"
	"log/slog"
	"qaagent/internal/browser"
	"qaagent/pkg/types"
	"time"
)

// PerformanceCollector collects performance metrics from the browser
type PerformanceCollector struct {
	browser *browser.Browser
}

// NewPerformanceCollector creates a new performance collector
func NewPerformanceCollector(b *browser.Browser) *PerformanceCollector {
	return &PerformanceCollector{browser: b}
}

// CollectMetrics collects performance metrics from the current page
func (pc *PerformanceCollector) CollectMetrics(ctx context.Context) (*types.PerformanceMetrics, error) {
	slog.Info("Collecting performance metrics")

	metrics := &types.PerformanceMetrics{}

	// Get performance timing data
	timingData, err := pc.getPerformanceTiming()
	if err != nil {
		slog.Warn("Failed to get performance timing", "error", err)
	} else {
		metrics.PageLoadTime = timingData.LoadTime
		metrics.FirstContentfulPaint = timingData.FirstContentfulPaint
		metrics.LargestContentfulPaint = timingData.LargestContentfulPaint
		metrics.TimeToInteractive = timingData.TimeToInteractive
		metrics.TotalBlockingTime = timingData.TotalBlockingTime
		metrics.CumulativeLayoutShift = timingData.CumulativeLayoutShift
	}

	// Get network metrics
	networkMetrics, err := pc.getNetworkMetrics()
	if err != nil {
		slog.Warn("Failed to get network metrics", "error", err)
	} else {
		metrics.NetworkRequests = networkMetrics.TotalRequests
		metrics.FailedRequests = networkMetrics.FailedRequests
	}

	return metrics, nil
}

// PerformanceTimingData contains performance timing information
type PerformanceTimingData struct {
	LoadTime               time.Duration
	FirstContentfulPaint   time.Duration
	LargestContentfulPaint time.Duration
	TimeToInteractive      time.Duration
	TotalBlockingTime      time.Duration
	CumulativeLayoutShift  float64
}

// getPerformanceTiming extracts performance timing from the browser
func (pc *PerformanceCollector) getPerformanceTiming() (*PerformanceTimingData, error) {
	js := `
	(function() {
		const perf = performance.getEntriesByType('navigation')[0];
		const paint = performance.getEntriesByType('paint');
		const fcp = paint.find(e => e.name === 'first-contentful-paint');
		const lcp = performance.getEntriesByType('largest-contentful-paint');
		
		// Calculate TTI (simplified)
		const domContentLoaded = perf.domContentLoadedEventEnd - perf.domContentLoadedEventStart;
		
		// Calculate TBT (simplified - sum of long tasks)
		const longTasks = performance.getEntriesByType('longtask') || [];
		let tbt = 0;
		longTasks.forEach(task => {
			if (task.duration > 50) {
				tbt += task.duration - 50;
			}
		});
		
		// Get CLS
		let cls = 0;
		if (window.performance && window.performance.getEntriesByType) {
			const layoutShifts = performance.getEntriesByType('layout-shift') || [];
			layoutShifts.forEach(shift => {
				if (!shift.hadRecentInput) {
					cls += shift.value;
				}
			});
		}
		
		return {
			loadTime: perf.loadEventEnd - perf.fetchStart,
			firstContentfulPaint: fcp ? fcp.startTime : 0,
			largestContentfulPaint: lcp.length > 0 ? lcp[lcp.length - 1].renderTime : 0,
			timeToInteractive: domContentLoaded,
			totalBlockingTime: tbt,
			cumulativeLayoutShift: cls
		};
	})();
	`

	var result map[string]interface{}
	if err := pc.browser.Evaluate(js, &result); err != nil {
		return nil, fmt.Errorf("failed to evaluate performance timing: %w", err)
	}

	data := &PerformanceTimingData{}

	if loadTime, ok := result["loadTime"].(float64); ok {
		data.LoadTime = time.Duration(loadTime) * time.Millisecond
	}
	if fcp, ok := result["firstContentfulPaint"].(float64); ok {
		data.FirstContentfulPaint = time.Duration(fcp) * time.Millisecond
	}
	if lcp, ok := result["largestContentfulPaint"].(float64); ok {
		data.LargestContentfulPaint = time.Duration(lcp) * time.Millisecond
	}
	if tti, ok := result["timeToInteractive"].(float64); ok {
		data.TimeToInteractive = time.Duration(tti) * time.Millisecond
	}
	if tbt, ok := result["totalBlockingTime"].(float64); ok {
		data.TotalBlockingTime = time.Duration(tbt) * time.Millisecond
	}
	if cls, ok := result["cumulativeLayoutShift"].(float64); ok {
		data.CumulativeLayoutShift = cls
	}

	return data, nil
}

// NetworkMetrics contains network request information
type NetworkMetrics struct {
	TotalRequests  int
	FailedRequests int
}

// getNetworkMetrics extracts network metrics from the browser
func (pc *PerformanceCollector) getNetworkMetrics() (*NetworkMetrics, error) {
	js := `
	(function() {
		const resources = performance.getEntriesByType('resource');
		let failed = 0;
		resources.forEach(resource => {
			if (resource.transferSize === 0 && resource.decodedBodySize === 0 && resource.duration > 0) {
				failed++;
			}
		});
		return {
			totalRequests: resources.length,
			failedRequests: failed
		};
	})();
	`

	var result map[string]interface{}
	if err := pc.browser.Evaluate(js, &result); err != nil {
		return nil, fmt.Errorf("failed to evaluate network metrics: %w", err)
	}

	metrics := &NetworkMetrics{}
	if total, ok := result["totalRequests"].(float64); ok {
		metrics.TotalRequests = int(total)
	}
	if failed, ok := result["failedRequests"].(float64); ok {
		metrics.FailedRequests = int(failed)
	}

	return metrics, nil
}

// MeasurePageLoad measures page load time
func (pc *PerformanceCollector) MeasurePageLoad(ctx context.Context, url string) (time.Duration, error) {
	start := time.Now()
	if err := pc.browser.Navigate(url); err != nil {
		return 0, err
	}
	
	// Wait for page to be ready
	time.Sleep(2 * time.Second)
	
	duration := time.Since(start)
	return duration, nil
}

