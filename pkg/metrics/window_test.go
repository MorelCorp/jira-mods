package metrics

import (
	"testing"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/leadtime"
)

func TestCalculator_CalculateRolling(t *testing.T) {
	calc := New()
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	// Create lead times spread over 30 days
	leadTimes := make([]leadtime.LeadTime, 30)
	for i := 0; i < 30; i++ {
		leadTimes[i] = leadtime.LeadTime{
			Duration: time.Duration(i+1) * time.Hour,
			EndTime:  baseTime.Add(time.Duration(i) * 24 * time.Hour),
		}
	}

	// 7-day rolling window with daily steps
	window := WindowConfig{
		Size: 7 * 24 * time.Hour,
		Step: 24 * time.Hour,
	}

	result := calc.CalculateRolling(leadTimes, window, nil)

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if len(result.Windows) == 0 {
		t.Fatal("Expected at least one window")
	}

	// Check that windows have expected structure
	for _, w := range result.Windows {
		windowDuration := w.WindowEnd.Sub(w.WindowStart)
		if windowDuration != window.Size {
			t.Errorf("Window size mismatch: got %v, want %v", windowDuration, window.Size)
		}
	}
}

func TestCalculator_CalculateRolling_Empty(t *testing.T) {
	calc := New()

	window := WindowConfig{
		Size: 7 * 24 * time.Hour,
		Step: 24 * time.Hour,
	}

	result := calc.CalculateRolling(nil, window, nil)

	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.IsEmpty() {
		t.Error("Expected empty result for nil input")
	}
}

func TestCalculator_CalculateRolling_UseStartTime(t *testing.T) {
	calc := New()
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	leadTimes := []leadtime.LeadTime{
		{
			StartTime: baseTime,
			EndTime:   baseTime.Add(10 * 24 * time.Hour),
			Duration:  10 * 24 * time.Hour,
		},
		{
			StartTime: baseTime.Add(5 * 24 * time.Hour),
			EndTime:   baseTime.Add(20 * 24 * time.Hour),
			Duration:  15 * 24 * time.Hour,
		},
	}

	window := WindowConfig{
		Size: 7 * 24 * time.Hour,
		Step: 7 * 24 * time.Hour,
	}

	// Use StartTime for windowing
	opts := &MetricsOptions{TimeField: "StartTime"}
	result := calc.CalculateRolling(leadTimes, window, opts)

	if result == nil || len(result.Windows) == 0 {
		t.Fatal("Expected windows")
	}

	// First window should contain first lead time
	if result.Windows[0].SampleSize == 0 {
		t.Error("Expected first window to have samples when using StartTime")
	}
}

func TestCalculator_CalculateTrend(t *testing.T) {
	calc := New()

	tests := []struct {
		name     string
		medians  []time.Duration
		expected Trend
	}{
		{
			name:     "increasing trend",
			medians:  []time.Duration{1 * time.Hour, 2 * time.Hour, 3 * time.Hour, 4 * time.Hour, 5 * time.Hour, 6 * time.Hour},
			expected: TrendUp,
		},
		{
			name:     "decreasing trend",
			medians:  []time.Duration{6 * time.Hour, 5 * time.Hour, 4 * time.Hour, 3 * time.Hour, 2 * time.Hour, 1 * time.Hour},
			expected: TrendDown,
		},
		{
			name:     "stable trend",
			medians:  []time.Duration{5 * time.Hour, 5 * time.Hour, 5 * time.Hour, 5 * time.Hour, 5 * time.Hour, 5 * time.Hour},
			expected: TrendStable,
		},
		{
			name:     "too few windows",
			medians:  []time.Duration{1 * time.Hour, 2 * time.Hour},
			expected: TrendUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			windows := make([]WindowResult, len(tt.medians))
			for i, median := range tt.medians {
				windows[i] = WindowResult{
					Statistics: Statistics{Median: median},
				}
			}

			rolling := &RollingResult{Windows: windows}
			trend := calc.CalculateTrend(rolling)

			if trend != tt.expected {
				t.Errorf("Expected trend %v, got %v", tt.expected, trend)
			}
		})
	}
}

func TestCalculator_CompareWindows(t *testing.T) {
	calc := New()

	earlier := &WindowResult{
		Statistics: Statistics{Median: 10 * time.Hour},
	}
	later := &WindowResult{
		Statistics: Statistics{Median: 12 * time.Hour},
	}

	// 20% increase
	change := calc.CompareWindows(earlier, later)
	if change < 19 || change > 21 {
		t.Errorf("Expected ~20%% change, got %.1f%%", change)
	}

	// Test with decrease
	later.Statistics.Median = 8 * time.Hour
	change = calc.CompareWindows(earlier, later)
	if change > -19 || change < -21 {
		t.Errorf("Expected ~-20%% change, got %.1f%%", change)
	}

	// Test nil cases
	if calc.CompareWindows(nil, later) != 0 {
		t.Error("Expected 0 for nil earlier")
	}
	if calc.CompareWindows(earlier, nil) != 0 {
		t.Error("Expected 0 for nil later")
	}
}

func TestGroupByPeriod(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	leadTimes := []leadtime.LeadTime{
		{EndTime: baseTime},
		{EndTime: baseTime.Add(1 * time.Hour)},
		{EndTime: baseTime.Add(24 * time.Hour)},
		{EndTime: baseTime.Add(48 * time.Hour)},
	}

	// Group by day
	groups := GroupByPeriod(leadTimes, "day", nil)

	// Should have 3 days (Jan 15, 16, 17)
	if len(groups) != 3 {
		t.Errorf("Expected 3 day groups, got %d", len(groups))
	}

	// Jan 15 should have 2 items
	jan15 := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	if len(groups[jan15]) != 2 {
		t.Errorf("Expected 2 items on Jan 15, got %d", len(groups[jan15]))
	}
}

func TestWindowConfig_Helpers(t *testing.T) {
	daily := NewDailyWindow(7)
	if daily.Size != 7*24*time.Hour {
		t.Errorf("Expected 7-day size, got %v", daily.Size)
	}
	if daily.Step != 24*time.Hour {
		t.Errorf("Expected daily step, got %v", daily.Step)
	}

	weekly := NewWeeklyWindow(4)
	if weekly.Size != 4*7*24*time.Hour {
		t.Errorf("Expected 4-week size, got %v", weekly.Size)
	}
	if weekly.Step != 7*24*time.Hour {
		t.Errorf("Expected weekly step, got %v", weekly.Step)
	}

	monthly := NewMonthlyWindow(3)
	if monthly.Size != 3*30*24*time.Hour {
		t.Errorf("Expected 3-month size, got %v", monthly.Size)
	}
	if monthly.Step != 30*24*time.Hour {
		t.Errorf("Expected monthly step, got %v", monthly.Step)
	}
}

func TestRollingResult_Helpers(t *testing.T) {
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	result := &RollingResult{
		Windows: []WindowResult{
			{WindowStart: baseTime, Statistics: Statistics{Median: time.Hour}},
			{WindowStart: baseTime.Add(24 * time.Hour), Statistics: Statistics{Median: 2 * time.Hour}},
			{WindowStart: baseTime.Add(48 * time.Hour), Statistics: Statistics{Median: 3 * time.Hour}},
		},
	}

	oldest := result.Oldest()
	if oldest == nil || oldest.Statistics.Median != time.Hour {
		t.Error("Oldest() should return first window")
	}

	latest := result.Latest()
	if latest == nil || latest.Statistics.Median != 3*time.Hour {
		t.Error("Latest() should return last window")
	}

	// Test empty
	empty := &RollingResult{}
	if empty.Oldest() != nil {
		t.Error("Oldest() should return nil for empty result")
	}
	if empty.Latest() != nil {
		t.Error("Latest() should return nil for empty result")
	}
}
