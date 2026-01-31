package leadtime

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/jira"
)

// Calculator computes lead times from Jira issues.
type Calculator struct {
	client *jira.Client
}

// New creates a new lead time calculator.
func New(client *jira.Client) *Calculator {
	return &Calculator{client: client}
}

// Calculate fetches issues and computes lead times.
func (c *Calculator) Calculate(ctx context.Context, opts CalculatorOptions) (*Result, error) {
	jql := c.buildJQL(opts)

	issues, err := c.client.SearchAllIssues(ctx, jql, &jira.SearchOptions{
		Expand: []string{"changelog"},
	})
	if err != nil {
		return nil, fmt.Errorf("leadtime: failed to fetch issues: %w", err)
	}

	return c.CalculateForIssues(issues, opts), nil
}

// CalculateForIssues computes lead times from provided issues.
func (c *Calculator) CalculateForIssues(issues []jira.Issue, opts CalculatorOptions) *Result {
	result := &Result{
		Config:    opts.States,
		LeadTimes: make([]LeadTime, 0, len(issues)),
		Errors:    make([]IssueError, 0),
	}

	for _, issue := range issues {
		lt, err := c.calculateForIssue(&issue, opts)
		if err != nil {
			result.Errors = append(result.Errors, IssueError{
				IssueKey: issue.Key,
				Reason:   err.Error(),
			})
			continue
		}
		if lt != nil {
			result.LeadTimes = append(result.LeadTimes, *lt)
		}
	}

	result.IssueCount = len(result.LeadTimes)
	return result
}

// calculateForIssue computes lead time for a single issue.
func (c *Calculator) calculateForIssue(issue *jira.Issue, opts CalculatorOptions) (*LeadTime, error) {
	transitions := ParseTransitions(issue)

	// Find start time
	var startTime *time.Time
	if opts.UseFirstStartOccurrence {
		startTime = FindFirstTransitionTo(transitions, opts.States.StartStates)
	} else {
		// Find last occurrence before end state
		endTime := FindLastTransitionTo(transitions, opts.States.EndStates)
		if endTime != nil {
			startTime = FindLastTransitionToBefore(transitions, opts.States.StartStates, *endTime)
		}
	}

	// Check if issue was created directly in start state
	if startTime == nil && len(transitions) > 0 {
		initialStatus := transitions[0].FromStatus
		if opts.States.MatchesStart(initialStatus) {
			// Issue was created in start state - use creation time
			createdAt := issue.Fields.Created.Time
			startTime = &createdAt
		}
	}

	if startTime == nil {
		return nil, fmt.Errorf("never reached start state %v", opts.States.StartStates)
	}

	// Find end time
	var endTime *time.Time
	if opts.UseLastEndOccurrence {
		endTime = FindLastTransitionTo(transitions, opts.States.EndStates)
	} else {
		// Find first occurrence after start state
		endTime = FindFirstTransitionToAfter(transitions, opts.States.EndStates, *startTime)
	}

	if endTime == nil {
		return nil, fmt.Errorf("never reached end state %v", opts.States.EndStates)
	}

	if endTime.Before(*startTime) {
		return nil, fmt.Errorf("end time (%v) before start time (%v)", endTime, startTime)
	}

	// Determine which specific states were matched
	startState := findMatchedState(transitions, opts.States.StartStates, *startTime)
	endState := findMatchedState(transitions, opts.States.EndStates, *endTime)

	return &LeadTime{
		IssueKey:   issue.Key,
		StartState: startState,
		EndState:   endState,
		StartTime:  *startTime,
		EndTime:    *endTime,
		Duration:   endTime.Sub(*startTime),
	}, nil
}

// findMatchedState finds which state from the list was matched at the given time.
func findMatchedState(transitions []StateTransition, states []string, t time.Time) string {
	for _, trans := range transitions {
		if trans.Timestamp.Equal(t) {
			for _, s := range states {
				if equalIgnoreCase(s, trans.ToStatus) {
					return trans.ToStatus
				}
			}
		}
	}
	// Fallback to first state in list
	if len(states) > 0 {
		return states[0]
	}
	return ""
}

// buildJQL constructs a JQL query from the options.
func (c *Calculator) buildJQL(opts CalculatorOptions) string {
	var parts []string

	// Project filter
	if len(opts.Projects) > 0 {
		escapedProjects := make([]string, len(opts.Projects))
		for i, p := range opts.Projects {
			escapedProjects[i] = escapeJQL(p)
		}
		parts = append(parts, fmt.Sprintf("project in (%s)", strings.Join(escapedProjects, ",")))
	}

	// Issue type exclusions
	excludedTypes := opts.ExcludedIssueTypes
	if len(excludedTypes) == 0 {
		excludedTypes = []string{"Epic"}
	}
	if len(excludedTypes) > 0 {
		escapedTypes := make([]string, len(excludedTypes))
		for i, t := range excludedTypes {
			escapedTypes[i] = escapeJQL(t)
		}
		parts = append(parts, fmt.Sprintf("issuetype not in (%s)", strings.Join(escapedTypes, ",")))
	}

	// Date filters
	if opts.StartDate != nil {
		parts = append(parts, fmt.Sprintf("created >= '%s'", opts.StartDate.Format("2006-01-02")))
	}
	if opts.EndDate != nil {
		parts = append(parts, fmt.Sprintf("created <= '%s'", opts.EndDate.Format("2006-01-02")))
	}

	// Must have reached one of the end states
	endStateConditions := make([]string, len(opts.States.EndStates))
	for i, state := range opts.States.EndStates {
		endStateConditions[i] = fmt.Sprintf("status WAS %s", escapeJQL(state))
	}
	if len(endStateConditions) > 0 {
		parts = append(parts, fmt.Sprintf("(%s)", strings.Join(endStateConditions, " OR ")))
	}

	// Additional JQL
	if opts.AdditionalJQL != "" {
		parts = append(parts, "("+opts.AdditionalJQL+")")
	}

	return strings.Join(parts, " AND ")
}

// escapeJQL escapes a string for use in JQL.
func escapeJQL(s string) string {
	// If string contains spaces or special characters, wrap in quotes
	if strings.ContainsAny(s, " \"'()-+") {
		// Escape existing quotes
		s = strings.ReplaceAll(s, `"`, `\"`)
		return `"` + s + `"`
	}
	return s
}
