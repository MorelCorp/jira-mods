package metrics

import (
	"sort"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/leadtime"
)

// CalculateRolling computes statistics over rolling time windows.
func (c *Calculator) CalculateRolling(leadTimes []leadtime.LeadTime, window WindowConfig, opts *MetricsOptions) *RollingResult {
	if len(leadTimes) == 0 {
		return &RollingResult{Config: window}
	}

	if opts == nil {
		opts = DefaultMetricsOptions()
	}

	// Find time range
	minTime, maxTime := findTimeRange(leadTimes, opts.TimeField)

	result := &RollingResult{
		Config:  window,
		Windows: make([]WindowResult, 0),
	}

	// Align window start to beginning of day for cleaner boundaries
	windowStart := time.Date(minTime.Year(), minTime.Month(), minTime.Day(), 0, 0, 0, 0, minTime.Location())

	for !windowStart.After(maxTime) {
		windowEnd := windowStart.Add(window.Size)

		// Filter lead times for this window
		windowLeadTimes := filterByTimeWindow(leadTimes, windowStart, windowEnd, opts.TimeField)

		if len(windowLeadTimes) > 0 {
			result.Windows = append(result.Windows, WindowResult{
				WindowStart: windowStart,
				WindowEnd:   windowEnd,
				Statistics:  c.Calculate(windowLeadTimes),
				SampleSize:  len(windowLeadTimes),
			})
		}

		windowStart = windowStart.Add(window.Step)
	}

	return result
}

// CalculateRollingWithEmptyWindows includes windows with no data (Statistics will be empty).
func (c *Calculator) CalculateRollingWithEmptyWindows(leadTimes []leadtime.LeadTime, window WindowConfig, opts *MetricsOptions) *RollingResult {
	if opts == nil {
		opts = DefaultMetricsOptions()
	}

	// Find time range
	minTime, maxTime := findTimeRange(leadTimes, opts.TimeField)
	if minTime.IsZero() {
		return &RollingResult{Config: window}
	}

	result := &RollingResult{
		Config:  window,
		Windows: make([]WindowResult, 0),
	}

	windowStart := time.Date(minTime.Year(), minTime.Month(), minTime.Day(), 0, 0, 0, 0, minTime.Location())

	for !windowStart.After(maxTime) {
		windowEnd := windowStart.Add(window.Size)

		windowLeadTimes := filterByTimeWindow(leadTimes, windowStart, windowEnd, opts.TimeField)

		result.Windows = append(result.Windows, WindowResult{
			WindowStart: windowStart,
			WindowEnd:   windowEnd,
			Statistics:  c.Calculate(windowLeadTimes),
			SampleSize:  len(windowLeadTimes),
		})

		windowStart = windowStart.Add(window.Step)
	}

	return result
}

// CalculateForTimeRange computes statistics for a specific time range.
func (c *Calculator) CalculateForTimeRange(leadTimes []leadtime.LeadTime, start, end time.Time, opts *MetricsOptions) Statistics {
	if opts == nil {
		opts = DefaultMetricsOptions()
	}

	filtered := filterByTimeWindow(leadTimes, start, end, opts.TimeField)
	return c.Calculate(filtered)
}

// CalculateTimeSeries creates a time series of a specific metric over time.
// metricFunc is called for each lead time to extract the desired metric.
func (c *Calculator) CalculateTimeSeries(leadTimes []leadtime.LeadTime, opts *MetricsOptions) TimeSeries {
	if opts == nil {
		opts = DefaultMetricsOptions()
	}

	series := TimeSeries{
		Points: make([]TimePoint, len(leadTimes)),
	}

	for i, lt := range leadTimes {
		t := getTime(lt, opts.TimeField)
		series.Points[i] = TimePoint{
			Time:  t,
			Value: lt.Duration,
		}
	}

	// Sort by time
	sort.Slice(series.Points, func(i, j int) bool {
		return series.Points[i].Time.Before(series.Points[j].Time)
	})

	return series
}

// CalculateTrend determines if lead times are trending up, down, or stable.
// Uses simple linear regression on the rolling median.
func (c *Calculator) CalculateTrend(rolling *RollingResult) Trend {
	if rolling == nil || len(rolling.Windows) < 3 {
		return TrendUnknown
	}

	// Calculate average median for first and last third of windows
	third := len(rolling.Windows) / 3
	if third == 0 {
		third = 1
	}

	var firstSum, lastSum time.Duration
	for i := 0; i < third; i++ {
		firstSum += rolling.Windows[i].Statistics.Median
	}
	for i := len(rolling.Windows) - third; i < len(rolling.Windows); i++ {
		lastSum += rolling.Windows[i].Statistics.Median
	}

	firstAvg := firstSum / time.Duration(third)
	lastAvg := lastSum / time.Duration(third)

	// Consider 10% change as significant
	threshold := firstAvg / 10
	if threshold < time.Hour {
		threshold = time.Hour
	}

	diff := lastAvg - firstAvg
	if diff > threshold {
		return TrendUp
	} else if diff < -threshold {
		return TrendDown
	}
	return TrendStable
}

// CompareWindows compares two window results and returns the percentage change.
func (c *Calculator) CompareWindows(earlier, later *WindowResult) float64 {
	if earlier == nil || later == nil {
		return 0
	}
	if earlier.Statistics.Median == 0 {
		return 0
	}

	diff := float64(later.Statistics.Median - earlier.Statistics.Median)
	return (diff / float64(earlier.Statistics.Median)) * 100
}

// findTimeRange finds the minimum and maximum times in a set of lead times.
func findTimeRange(leadTimes []leadtime.LeadTime, timeField string) (min, max time.Time) {
	if len(leadTimes) == 0 {
		return
	}

	min = getTime(leadTimes[0], timeField)
	max = min

	for _, lt := range leadTimes[1:] {
		t := getTime(lt, timeField)
		if t.Before(min) {
			min = t
		}
		if t.After(max) {
			max = t
		}
	}

	return
}

// filterByTimeWindow filters lead times to those within the specified window.
func filterByTimeWindow(leadTimes []leadtime.LeadTime, start, end time.Time, timeField string) []leadtime.LeadTime {
	var filtered []leadtime.LeadTime

	for _, lt := range leadTimes {
		t := getTime(lt, timeField)

		// Include if time is within [start, end)
		if (t.Equal(start) || t.After(start)) && t.Before(end) {
			filtered = append(filtered, lt)
		}
	}

	return filtered
}

// getTime extracts the specified time field from a lead time.
func getTime(lt leadtime.LeadTime, timeField string) time.Time {
	if timeField == "StartTime" {
		return lt.StartTime
	}
	return lt.EndTime
}

// GroupByPeriod groups lead times by a time period (day, week, month).
func GroupByPeriod(leadTimes []leadtime.LeadTime, period string, opts *MetricsOptions) map[time.Time][]leadtime.LeadTime {
	if opts == nil {
		opts = DefaultMetricsOptions()
	}

	groups := make(map[time.Time][]leadtime.LeadTime)

	for _, lt := range leadTimes {
		t := getTime(lt, opts.TimeField)
		var key time.Time

		switch period {
		case "day":
			key = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		case "week":
			// Start of week (Monday)
			weekday := int(t.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			key = time.Date(t.Year(), t.Month(), t.Day()-(weekday-1), 0, 0, 0, 0, t.Location())
		case "month":
			key = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
		case "quarter":
			quarter := (int(t.Month())-1)/3*3 + 1
			key = time.Date(t.Year(), time.Month(quarter), 1, 0, 0, 0, 0, t.Location())
		case "year":
			key = time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
		default:
			key = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
		}

		groups[key] = append(groups[key], lt)
	}

	return groups
}
