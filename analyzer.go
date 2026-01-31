// Package jiramods provides tools for analyzing Jira lead time metrics.
package jiramods

import (
	"context"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/jira"
	"github.com/MorelCorp/jira-mods/pkg/leadtime"
	"github.com/MorelCorp/jira-mods/pkg/metrics"
)

// Analyzer provides high-level lead time analysis capabilities.
type Analyzer struct {
	jiraClient   *jira.Client
	leadTimeCalc *leadtime.Calculator
	metricsCalc  *metrics.Calculator
}

// Config holds configuration for the Analyzer.
type Config struct {
	// JiraBaseURL is the base URL of your Jira instance.
	// Example: "https://yourcompany.atlassian.net"
	JiraBaseURL string

	// JiraEmail is the email address for authentication.
	JiraEmail string

	// JiraAPIToken is the API token for authentication.
	// Generate at: https://id.atlassian.com/manage/api-tokens
	JiraAPIToken string

	// HTTPTimeout is the timeout for HTTP requests. Default: 30s.
	HTTPTimeout time.Duration
}

// New creates a new Analyzer with the given configuration.
func New(cfg Config) (*Analyzer, error) {
	jiraClient, err := jira.New(jira.Config{
		BaseURL:  cfg.JiraBaseURL,
		Email:    cfg.JiraEmail,
		APIToken: cfg.JiraAPIToken,
		Timeout:  cfg.HTTPTimeout,
	})
	if err != nil {
		return nil, err
	}

	return &Analyzer{
		jiraClient:   jiraClient,
		leadTimeCalc: leadtime.New(jiraClient),
		metricsCalc:  metrics.New(),
	}, nil
}

// AnalysisOptions configures a lead time analysis run.
type AnalysisOptions struct {
	// Projects to analyze (empty = all accessible projects)
	Projects []string

	// StartStates are the states that start the lead time clock.
	// Examples: "In Progress", "In Development"
	// Multiple states can be specified to handle workflow variations.
	StartStates []string

	// EndStates are the states that stop the lead time clock.
	// Examples: "Done", "Closed"
	EndStates []string

	// StartDate filters issues created on or after this date.
	StartDate *time.Time

	// EndDate filters issues created on or before this date.
	EndDate *time.Time

	// RollingWindow configures rolling window calculations.
	// If nil, only overall statistics are calculated.
	RollingWindow *metrics.WindowConfig

	// AdditionalJQL adds extra JQL filters to the query.
	AdditionalJQL string

	// ExcludedIssueTypes are issue types to exclude. Default: ["Epic"]
	ExcludedIssueTypes []string
}

// AnalysisResult contains the complete results of a lead time analysis.
type AnalysisResult struct {
	// Projects that were analyzed
	Projects []string

	// States configuration used
	States leadtime.StateConfig

	// Overall statistics across all issues
	Overall metrics.Statistics

	// Rolling window statistics (nil if not requested)
	Rolling *metrics.RollingResult

	// Trend direction (up = lead times increasing, down = decreasing)
	Trend metrics.Trend

	// TotalIssues is the number of issues found
	TotalIssues int

	// ProcessedIssues is the number of issues successfully processed
	ProcessedIssues int

	// Errors contains issues that couldn't be processed
	Errors []leadtime.IssueError

	// LeadTimes contains the individual lead time data
	LeadTimes []leadtime.LeadTime
}

// Analyze performs a complete lead time analysis.
func (a *Analyzer) Analyze(ctx context.Context, opts AnalysisOptions) (*AnalysisResult, error) {
	// Build state config
	stateConfig := leadtime.StateConfig{
		StartStates: opts.StartStates,
		EndStates:   opts.EndStates,
	}

	// Calculate lead times
	calcOpts := leadtime.CalculatorOptions{
		States:                  stateConfig,
		Projects:                opts.Projects,
		StartDate:               opts.StartDate,
		EndDate:                 opts.EndDate,
		UseFirstStartOccurrence: true,
		UseLastEndOccurrence:    true,
		AdditionalJQL:           opts.AdditionalJQL,
		ExcludedIssueTypes:      opts.ExcludedIssueTypes,
	}

	ltResult, err := a.leadTimeCalc.Calculate(ctx, calcOpts)
	if err != nil {
		return nil, err
	}

	// Calculate overall statistics
	overall := a.metricsCalc.Calculate(ltResult.LeadTimes)

	// Calculate rolling statistics if configured
	var rolling *metrics.RollingResult
	var trend metrics.Trend
	if opts.RollingWindow != nil {
		rolling = a.metricsCalc.CalculateRolling(ltResult.LeadTimes, *opts.RollingWindow, nil)
		trend = a.metricsCalc.CalculateTrend(rolling)
	}

	return &AnalysisResult{
		Projects:        opts.Projects,
		States:          ltResult.Config,
		Overall:         overall,
		Rolling:         rolling,
		Trend:           trend,
		TotalIssues:     ltResult.IssueCount + len(ltResult.Errors),
		ProcessedIssues: ltResult.IssueCount,
		Errors:          ltResult.Errors,
		LeadTimes:       ltResult.LeadTimes,
	}, nil
}

// AnalyzeMultipleProjects analyzes multiple projects and returns separate results.
func (a *Analyzer) AnalyzeMultipleProjects(ctx context.Context, projects []string, opts AnalysisOptions) (map[string]*AnalysisResult, error) {
	results := make(map[string]*AnalysisResult)

	for _, project := range projects {
		projectOpts := opts
		projectOpts.Projects = []string{project}

		result, err := a.Analyze(ctx, projectOpts)
		if err != nil {
			return nil, err
		}
		results[project] = result
	}

	return results, nil
}

// GetProjects returns all accessible Jira projects.
func (a *Analyzer) GetProjects(ctx context.Context) ([]jira.Project, error) {
	return a.jiraClient.GetAllProjects(ctx)
}

// GetProjectsByKeys returns specific projects by their keys.
func (a *Analyzer) GetProjectsByKeys(ctx context.Context, keys []string) ([]jira.Project, error) {
	return a.jiraClient.GetProjectsByKeys(ctx, keys)
}

// JiraClient returns the underlying Jira client for advanced operations.
func (a *Analyzer) JiraClient() *jira.Client {
	return a.jiraClient
}

// LeadTimeCalculator returns the underlying lead time calculator.
func (a *Analyzer) LeadTimeCalculator() *leadtime.Calculator {
	return a.leadTimeCalc
}

// MetricsCalculator returns the underlying metrics calculator.
func (a *Analyzer) MetricsCalculator() *metrics.Calculator {
	return a.metricsCalc
}

// QuickAnalysis is a convenience method for simple analysis with common defaults.
func (a *Analyzer) QuickAnalysis(ctx context.Context, projects []string, startState, endState string) (*AnalysisResult, error) {
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)

	return a.Analyze(ctx, AnalysisOptions{
		Projects:    projects,
		StartStates: []string{startState},
		EndStates:   []string{endState},
		StartDate:   &thirtyDaysAgo,
		RollingWindow: &metrics.WindowConfig{
			Size: 7 * 24 * time.Hour,  // 7-day windows
			Step: 24 * time.Hour,      // Daily steps
		},
	})
}
