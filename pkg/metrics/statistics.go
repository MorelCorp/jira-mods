package metrics

import (
	"sort"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/leadtime"
	"github.com/montanaflynn/stats"
)

// Calculator computes statistics from lead times.
type Calculator struct{}

// New creates a new metrics calculator.
func New() *Calculator {
	return &Calculator{}
}

// Calculate computes overall statistics for a set of lead times.
func (c *Calculator) Calculate(leadTimes []leadtime.LeadTime) Statistics {
	if len(leadTimes) == 0 {
		return Statistics{}
	}

	// Convert durations to float64 (nanoseconds)
	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	return c.calculateFromDurations(durations)
}

// CalculateFromDurations computes statistics from raw duration values.
func (c *Calculator) CalculateFromDurations(durations []time.Duration) Statistics {
	if len(durations) == 0 {
		return Statistics{}
	}

	floats := make([]float64, len(durations))
	for i, d := range durations {
		floats[i] = float64(d)
	}

	return c.calculateFromDurations(floats)
}

// calculateFromDurations computes statistics from float64 durations.
func (c *Calculator) calculateFromDurations(durations []float64) Statistics {
	if len(durations) == 0 {
		return Statistics{}
	}

	// Sort for percentile calculations
	sorted := make([]float64, len(durations))
	copy(sorted, durations)
	sort.Float64s(sorted)

	avg, _ := stats.Mean(sorted)
	median, _ := stats.Median(sorted)
	p90, _ := stats.Percentile(sorted, 90)
	p95, _ := stats.Percentile(sorted, 95)
	stdDev, _ := stats.StandardDeviation(sorted)
	min, _ := stats.Min(sorted)
	max, _ := stats.Max(sorted)
	sum, _ := stats.Sum(sorted)

	return Statistics{
		Count:   len(durations),
		Average: time.Duration(avg),
		Median:  time.Duration(median),
		P90:     time.Duration(p90),
		P95:     time.Duration(p95),
		Min:     time.Duration(min),
		Max:     time.Duration(max),
		StdDev:  time.Duration(stdDev),
		Sum:     time.Duration(sum),
	}
}

// Percentile calculates an arbitrary percentile.
func (c *Calculator) Percentile(leadTimes []leadtime.LeadTime, p float64) time.Duration {
	if len(leadTimes) == 0 || p < 0 || p > 100 {
		return 0
	}

	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	result, err := stats.Percentile(durations, p)
	if err != nil {
		return 0
	}
	return time.Duration(result)
}

// Variance calculates the variance of lead times.
func (c *Calculator) Variance(leadTimes []leadtime.LeadTime) time.Duration {
	if len(leadTimes) == 0 {
		return 0
	}

	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	result, err := stats.Variance(durations)
	if err != nil {
		return 0
	}
	return time.Duration(result)
}

// Mode calculates the most frequent lead time (rounded to hours).
func (c *Calculator) Mode(leadTimes []leadtime.LeadTime) time.Duration {
	if len(leadTimes) == 0 {
		return 0
	}

	// Round to hours for mode calculation
	counts := make(map[time.Duration]int)
	for _, lt := range leadTimes {
		rounded := lt.Duration.Round(time.Hour)
		counts[rounded]++
	}

	var mode time.Duration
	var maxCount int
	for d, count := range counts {
		if count > maxCount {
			maxCount = count
			mode = d
		}
	}

	return mode
}

// CoefficientOfVariation calculates CV (stddev / mean) as a percentage.
// Returns 0 if mean is 0.
func (c *Calculator) CoefficientOfVariation(leadTimes []leadtime.LeadTime) float64 {
	if len(leadTimes) == 0 {
		return 0
	}

	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	mean, _ := stats.Mean(durations)
	if mean == 0 {
		return 0
	}

	stdDev, _ := stats.StandardDeviation(durations)
	return (stdDev / mean) * 100
}

// InterquartileRange calculates IQR (Q3 - Q1).
func (c *Calculator) InterquartileRange(leadTimes []leadtime.LeadTime) time.Duration {
	if len(leadTimes) == 0 {
		return 0
	}

	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	q1, _ := stats.Percentile(durations, 25)
	q3, _ := stats.Percentile(durations, 75)

	return time.Duration(q3 - q1)
}

// Quartiles returns Q1, Q2 (median), and Q3.
func (c *Calculator) Quartiles(leadTimes []leadtime.LeadTime) (q1, q2, q3 time.Duration) {
	if len(leadTimes) == 0 {
		return 0, 0, 0
	}

	durations := make([]float64, len(leadTimes))
	for i, lt := range leadTimes {
		durations[i] = float64(lt.Duration)
	}

	q1f, _ := stats.Percentile(durations, 25)
	q2f, _ := stats.Percentile(durations, 50)
	q3f, _ := stats.Percentile(durations, 75)

	return time.Duration(q1f), time.Duration(q2f), time.Duration(q3f)
}
