// Package metrics provides statistical calculations for lead time data.
package metrics

import "time"

// Statistics contains calculated metrics for a set of lead times.
type Statistics struct {
	Count   int
	Average time.Duration
	Median  time.Duration
	P90     time.Duration
	P95     time.Duration
	Min     time.Duration
	Max     time.Duration
	StdDev  time.Duration
	Sum     time.Duration
}

// IsEmpty returns true if there are no samples.
func (s Statistics) IsEmpty() bool {
	return s.Count == 0
}

// WindowConfig defines a rolling window configuration.
type WindowConfig struct {
	Size time.Duration // Window size, e.g., 30 * 24 * time.Hour for 30 days
	Step time.Duration // Step between windows, e.g., 7 * 24 * time.Hour for weekly
}

// NewDailyWindow creates a window config for daily rolling windows.
func NewDailyWindow(days int) WindowConfig {
	return WindowConfig{
		Size: time.Duration(days) * 24 * time.Hour,
		Step: 24 * time.Hour,
	}
}

// NewWeeklyWindow creates a window config for weekly rolling windows.
func NewWeeklyWindow(weeks int) WindowConfig {
	return WindowConfig{
		Size: time.Duration(weeks) * 7 * 24 * time.Hour,
		Step: 7 * 24 * time.Hour,
	}
}

// NewMonthlyWindow creates a window config for monthly rolling windows (30-day approximation).
func NewMonthlyWindow(months int) WindowConfig {
	return WindowConfig{
		Size: time.Duration(months) * 30 * 24 * time.Hour,
		Step: 30 * 24 * time.Hour,
	}
}

// WindowResult contains statistics for a single time window.
type WindowResult struct {
	WindowStart time.Time
	WindowEnd   time.Time
	Statistics  Statistics
	SampleSize  int
}

// RollingResult contains results for multiple rolling windows.
type RollingResult struct {
	Config  WindowConfig
	Windows []WindowResult
}

// IsEmpty returns true if there are no windows.
func (r *RollingResult) IsEmpty() bool {
	return r == nil || len(r.Windows) == 0
}

// Latest returns the most recent window result.
func (r *RollingResult) Latest() *WindowResult {
	if r.IsEmpty() {
		return nil
	}
	return &r.Windows[len(r.Windows)-1]
}

// Oldest returns the oldest window result.
func (r *RollingResult) Oldest() *WindowResult {
	if r.IsEmpty() {
		return nil
	}
	return &r.Windows[0]
}

// MetricsOptions configures metrics calculation.
type MetricsOptions struct {
	// TimeField specifies which time field to use for windowing.
	// Valid values: "StartTime", "EndTime" (default)
	TimeField string
}

// DefaultMetricsOptions returns MetricsOptions with default values.
func DefaultMetricsOptions() *MetricsOptions {
	return &MetricsOptions{
		TimeField: "EndTime",
	}
}

// TimeSeries represents metrics over time for trend analysis.
type TimeSeries struct {
	Points []TimePoint
}

// TimePoint represents a single point in time with its metric value.
type TimePoint struct {
	Time  time.Time
	Value time.Duration
}

// Trend represents the trend direction of a metric.
type Trend int

const (
	TrendUnknown Trend = iota
	TrendUp
	TrendDown
	TrendStable
)

// String returns a string representation of the trend.
func (t Trend) String() string {
	switch t {
	case TrendUp:
		return "up"
	case TrendDown:
		return "down"
	case TrendStable:
		return "stable"
	default:
		return "unknown"
	}
}
