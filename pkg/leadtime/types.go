// Package leadtime provides lead time calculation for Jira issues.
package leadtime

import "time"

// StateTransition represents a status change event.
type StateTransition struct {
	IssueKey   string
	FromStatus string
	ToStatus   string
	Timestamp  time.Time
}

// LeadTime represents the time between two states for an issue.
type LeadTime struct {
	IssueKey   string
	StartState string
	EndState   string
	StartTime  time.Time
	EndTime    time.Time
	Duration   time.Duration
}

// StateConfig defines the states to measure between.
type StateConfig struct {
	StartStates []string // e.g., ["In Progress", "In Development"]
	EndStates   []string // e.g., ["Done", "Closed"]
}

// NewStateConfig creates a StateConfig with single start and end states.
func NewStateConfig(startState, endState string) StateConfig {
	return StateConfig{
		StartStates: []string{startState},
		EndStates:   []string{endState},
	}
}

// MatchesStart checks if a status matches any of the start states.
func (sc StateConfig) MatchesStart(status string) bool {
	return containsIgnoreCase(sc.StartStates, status)
}

// MatchesEnd checks if a status matches any of the end states.
func (sc StateConfig) MatchesEnd(status string) bool {
	return containsIgnoreCase(sc.EndStates, status)
}

// CalculatorOptions configures lead time calculation.
type CalculatorOptions struct {
	// States to measure between
	States StateConfig

	// Projects to include (empty = all)
	Projects []string

	// Time range filter (based on issue creation date)
	StartDate *time.Time
	EndDate   *time.Time

	// Whether to use first occurrence of start state (default: true)
	// If false, uses last occurrence before end state
	UseFirstStartOccurrence bool

	// Whether to use last occurrence of end state (default: true)
	// If false, uses first occurrence after start state
	UseLastEndOccurrence bool

	// Additional JQL filter to apply
	AdditionalJQL string

	// Issue types to exclude (default: ["Epic"])
	ExcludedIssueTypes []string
}

// DefaultOptions returns CalculatorOptions with sensible defaults.
func DefaultOptions(startState, endState string) CalculatorOptions {
	return CalculatorOptions{
		States:                  NewStateConfig(startState, endState),
		UseFirstStartOccurrence: true,
		UseLastEndOccurrence:    true,
		ExcludedIssueTypes:      []string{"Epic"},
	}
}

// Result contains lead time calculation results for a set of issues.
type Result struct {
	Config     StateConfig
	LeadTimes  []LeadTime
	IssueCount int
	Errors     []IssueError
}

// IssueError records an issue that couldn't be processed.
type IssueError struct {
	IssueKey string
	Reason   string
}

// containsIgnoreCase checks if a slice contains a string (case-insensitive).
func containsIgnoreCase(slice []string, s string) bool {
	for _, v := range slice {
		if equalIgnoreCase(v, s) {
			return true
		}
	}
	return false
}

// equalIgnoreCase compares two strings case-insensitively.
func equalIgnoreCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
