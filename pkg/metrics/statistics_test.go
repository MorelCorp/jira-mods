package metrics

import (
	"testing"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/leadtime"
)

func TestCalculator_Calculate(t *testing.T) {
	calc := New()

	// Test with sample data
	leadTimes := []leadtime.LeadTime{
		{Duration: 1 * time.Hour},
		{Duration: 2 * time.Hour},
		{Duration: 3 * time.Hour},
		{Duration: 4 * time.Hour},
		{Duration: 5 * time.Hour},
	}

	stats := calc.Calculate(leadTimes)

	if stats.Count != 5 {
		t.Errorf("Expected count 5, got %d", stats.Count)
	}

	// Average should be 3 hours
	expectedAvg := 3 * time.Hour
	if stats.Average != expectedAvg {
		t.Errorf("Expected average %v, got %v", expectedAvg, stats.Average)
	}

	// Median should be 3 hours
	expectedMedian := 3 * time.Hour
	if stats.Median != expectedMedian {
		t.Errorf("Expected median %v, got %v", expectedMedian, stats.Median)
	}

	// Min should be 1 hour
	if stats.Min != 1*time.Hour {
		t.Errorf("Expected min 1h, got %v", stats.Min)
	}

	// Max should be 5 hours
	if stats.Max != 5*time.Hour {
		t.Errorf("Expected max 5h, got %v", stats.Max)
	}
}

func TestCalculator_Calculate_Empty(t *testing.T) {
	calc := New()
	stats := calc.Calculate(nil)

	if stats.Count != 0 {
		t.Errorf("Expected count 0, got %d", stats.Count)
	}
	if !stats.IsEmpty() {
		t.Error("Expected IsEmpty() to return true")
	}
}

func TestCalculator_Percentile(t *testing.T) {
	calc := New()

	// Create 100 data points: 1h, 2h, 3h, ..., 100h
	leadTimes := make([]leadtime.LeadTime, 100)
	for i := 0; i < 100; i++ {
		leadTimes[i] = leadtime.LeadTime{Duration: time.Duration(i+1) * time.Hour}
	}

	// P50 should be around 50h
	p50 := calc.Percentile(leadTimes, 50)
	if p50 < 49*time.Hour || p50 > 51*time.Hour {
		t.Errorf("Expected P50 around 50h, got %v", p50)
	}

	// P90 should be around 90h
	p90 := calc.Percentile(leadTimes, 90)
	if p90 < 89*time.Hour || p90 > 91*time.Hour {
		t.Errorf("Expected P90 around 90h, got %v", p90)
	}

	// P95 should be around 95h
	p95 := calc.Percentile(leadTimes, 95)
	if p95 < 94*time.Hour || p95 > 96*time.Hour {
		t.Errorf("Expected P95 around 95h, got %v", p95)
	}
}

func TestCalculator_Percentile_Invalid(t *testing.T) {
	calc := New()
	leadTimes := []leadtime.LeadTime{{Duration: time.Hour}}

	// Invalid percentile values should return 0
	if calc.Percentile(leadTimes, -1) != 0 {
		t.Error("Expected 0 for negative percentile")
	}
	if calc.Percentile(leadTimes, 101) != 0 {
		t.Error("Expected 0 for percentile > 100")
	}
	if calc.Percentile(nil, 50) != 0 {
		t.Error("Expected 0 for nil slice")
	}
}

func TestCalculator_Quartiles(t *testing.T) {
	calc := New()

	// Create data: 1, 2, 3, 4, 5, 6, 7, 8
	leadTimes := make([]leadtime.LeadTime, 8)
	for i := 0; i < 8; i++ {
		leadTimes[i] = leadtime.LeadTime{Duration: time.Duration(i+1) * time.Hour}
	}

	q1, q2, q3 := calc.Quartiles(leadTimes)

	// Q1 should be around 2.5h
	if q1 < 2*time.Hour || q1 > 3*time.Hour {
		t.Errorf("Expected Q1 around 2-3h, got %v", q1)
	}

	// Q2 (median) should be around 4.5h
	if q2 < 4*time.Hour || q2 > 5*time.Hour {
		t.Errorf("Expected Q2 around 4-5h, got %v", q2)
	}

	// Q3 should be around 6.5h
	if q3 < 6*time.Hour || q3 > 7*time.Hour {
		t.Errorf("Expected Q3 around 6-7h, got %v", q3)
	}
}

func TestCalculator_InterquartileRange(t *testing.T) {
	calc := New()

	leadTimes := make([]leadtime.LeadTime, 8)
	for i := 0; i < 8; i++ {
		leadTimes[i] = leadtime.LeadTime{Duration: time.Duration(i+1) * time.Hour}
	}

	iqr := calc.InterquartileRange(leadTimes)

	// IQR = Q3 - Q1, should be around 4h
	if iqr < 3*time.Hour || iqr > 5*time.Hour {
		t.Errorf("Expected IQR around 4h, got %v", iqr)
	}
}

func TestCalculator_CoefficientOfVariation(t *testing.T) {
	calc := New()

	// Uniform data has low CV
	uniform := []leadtime.LeadTime{
		{Duration: 10 * time.Hour},
		{Duration: 10 * time.Hour},
		{Duration: 10 * time.Hour},
	}
	cvUniform := calc.CoefficientOfVariation(uniform)
	if cvUniform != 0 {
		t.Errorf("Expected CV 0 for uniform data, got %.2f", cvUniform)
	}

	// Variable data has higher CV
	variable := []leadtime.LeadTime{
		{Duration: 1 * time.Hour},
		{Duration: 10 * time.Hour},
		{Duration: 100 * time.Hour},
	}
	cvVariable := calc.CoefficientOfVariation(variable)
	if cvVariable < 100 {
		t.Errorf("Expected high CV for variable data, got %.2f", cvVariable)
	}
}
