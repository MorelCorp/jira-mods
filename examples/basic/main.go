// Package main demonstrates usage of the jira-mods library.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	jiramods "github.com/MorelCorp/jira-mods"
	"github.com/MorelCorp/jira-mods/pkg/metrics"
)

func main() {
	// Create analyzer with Jira credentials from environment
	analyzer, err := jiramods.New(jiramods.Config{
		JiraBaseURL:  os.Getenv("JIRA_BASE_URL"),  // e.g., "https://yourcompany.atlassian.net"
		JiraEmail:    os.Getenv("JIRA_EMAIL"),     // Your Jira email
		JiraAPIToken: os.Getenv("JIRA_API_TOKEN"), // API token from id.atlassian.com
	})
	if err != nil {
		log.Fatalf("Failed to create analyzer: %v", err)
	}

	ctx := context.Background()

	// Example 1: List available projects
	fmt.Println("=== Available Projects ===")
	projects, err := analyzer.GetProjects(ctx)
	if err != nil {
		log.Fatalf("Failed to get projects: %v", err)
	}
	for _, p := range projects {
		fmt.Printf("  %s: %s\n", p.Key, p.Name)
	}

	// Example 2: Quick analysis with defaults
	fmt.Println("\n=== Quick Analysis (Last 30 Days) ===")
	quickResult, err := analyzer.QuickAnalysis(ctx, []string{"PROJ"}, "In Progress", "Done")
	if err != nil {
		log.Fatalf("Quick analysis failed: %v", err)
	}
	printResult(quickResult)

	// Example 3: Full analysis with custom options
	fmt.Println("\n=== Full Analysis (Custom) ===")
	ninetyDaysAgo := time.Now().AddDate(0, 0, -90)

	fullResult, err := analyzer.Analyze(ctx, jiramods.AnalysisOptions{
		// Analyze multiple projects
		Projects: []string{"PROJ1", "PROJ2"},

		// Support multiple state names for start/end
		StartStates: []string{"In Progress", "In Development", "Doing"},
		EndStates:   []string{"Done", "Closed", "Resolved"},

		// Filter by date range
		StartDate: &ninetyDaysAgo,

		// Configure rolling windows (30-day windows, weekly steps)
		RollingWindow: &metrics.WindowConfig{
			Size: 30 * 24 * time.Hour,
			Step: 7 * 24 * time.Hour,
		},

		// Exclude certain issue types
		ExcludedIssueTypes: []string{"Epic", "Sub-task"},

		// Additional JQL filter
		AdditionalJQL: "labels = backend",
	})
	if err != nil {
		log.Fatalf("Full analysis failed: %v", err)
	}
	printResult(fullResult)

	// Example 4: Compare multiple projects
	fmt.Println("\n=== Project Comparison ===")
	projectResults, err := analyzer.AnalyzeMultipleProjects(ctx, []string{"PROJ1", "PROJ2"}, jiramods.AnalysisOptions{
		StartStates: []string{"In Progress"},
		EndStates:   []string{"Done"},
		StartDate:   &ninetyDaysAgo,
	})
	if err != nil {
		log.Fatalf("Project comparison failed: %v", err)
	}
	for project, result := range projectResults {
		fmt.Printf("\n%s:\n", project)
		fmt.Printf("  Issues: %d\n", result.ProcessedIssues)
		fmt.Printf("  Median Lead Time: %v\n", result.Overall.Median.Round(time.Hour))
	}

	// Example 5: Using the metrics calculator directly
	fmt.Println("\n=== Additional Metrics ===")
	if fullResult != nil && len(fullResult.LeadTimes) > 0 {
		metricsCalc := analyzer.MetricsCalculator()

		// Calculate quartiles
		q1, q2, q3 := metricsCalc.Quartiles(fullResult.LeadTimes)
		fmt.Printf("Quartiles: Q1=%v, Q2=%v, Q3=%v\n",
			q1.Round(time.Hour), q2.Round(time.Hour), q3.Round(time.Hour))

		// Calculate IQR
		iqr := metricsCalc.InterquartileRange(fullResult.LeadTimes)
		fmt.Printf("IQR: %v\n", iqr.Round(time.Hour))

		// Calculate coefficient of variation
		cv := metricsCalc.CoefficientOfVariation(fullResult.LeadTimes)
		fmt.Printf("Coefficient of Variation: %.1f%%\n", cv)

		// Custom percentile
		p80 := metricsCalc.Percentile(fullResult.LeadTimes, 80)
		fmt.Printf("P80: %v\n", p80.Round(time.Hour))
	}
}

func printResult(result *jiramods.AnalysisResult) {
	fmt.Printf("Projects: %v\n", result.Projects)
	fmt.Printf("States: %v -> %v\n", result.States.StartStates, result.States.EndStates)
	fmt.Printf("Issues: %d processed / %d total\n", result.ProcessedIssues, result.TotalIssues)

	if result.ProcessedIssues > 0 {
		fmt.Println("\n--- Overall Statistics ---")
		fmt.Printf("Average:  %v\n", result.Overall.Average.Round(time.Hour))
		fmt.Printf("Median:   %v\n", result.Overall.Median.Round(time.Hour))
		fmt.Printf("P90:      %v\n", result.Overall.P90.Round(time.Hour))
		fmt.Printf("P95:      %v\n", result.Overall.P95.Round(time.Hour))
		fmt.Printf("Min:      %v\n", result.Overall.Min.Round(time.Hour))
		fmt.Printf("Max:      %v\n", result.Overall.Max.Round(time.Hour))
		fmt.Printf("StdDev:   %v\n", result.Overall.StdDev.Round(time.Hour))
	}

	if result.Rolling != nil && len(result.Rolling.Windows) > 0 {
		fmt.Printf("\n--- Rolling Windows (%d) ---\n", len(result.Rolling.Windows))
		fmt.Printf("Trend: %s\n", result.Trend)

		// Show last 5 windows
		start := len(result.Rolling.Windows) - 5
		if start < 0 {
			start = 0
		}

		for _, w := range result.Rolling.Windows[start:] {
			fmt.Printf("  %s - %s: median=%v avg=%v (n=%d)\n",
				w.WindowStart.Format("2006-01-02"),
				w.WindowEnd.Format("2006-01-02"),
				w.Statistics.Median.Round(time.Hour),
				w.Statistics.Average.Round(time.Hour),
				w.SampleSize,
			)
		}
	}

	if len(result.Errors) > 0 {
		fmt.Printf("\n--- Errors (%d) ---\n", len(result.Errors))
		limit := 5
		if len(result.Errors) < limit {
			limit = len(result.Errors)
		}
		for _, e := range result.Errors[:limit] {
			fmt.Printf("  %s: %s\n", e.IssueKey, e.Reason)
		}
		if len(result.Errors) > 5 {
			fmt.Printf("  ... and %d more\n", len(result.Errors)-5)
		}
	}
}
