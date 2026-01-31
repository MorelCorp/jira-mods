package leadtime

import (
	"sort"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/jira"
)

// ParseTransitions extracts status transitions from issue changelog.
// Transitions are returned in chronological order.
func ParseTransitions(issue *jira.Issue) []StateTransition {
	var transitions []StateTransition

	if issue.Changelog == nil {
		return transitions
	}

	// Collect all status changes
	for _, history := range issue.Changelog.Histories {
		for _, item := range history.Items {
			if item.Field == "status" {
				transitions = append(transitions, StateTransition{
					IssueKey:   issue.Key,
					FromStatus: item.FromString,
					ToStatus:   item.ToString,
					Timestamp:  history.Created.Time,
				})
			}
		}
	}

	// Sort by timestamp (API may return in reverse chronological order)
	sort.Slice(transitions, func(i, j int) bool {
		return transitions[i].Timestamp.Before(transitions[j].Timestamp)
	})

	return transitions
}

// FindFirstTransitionTo finds when an issue first entered a matching state.
func FindFirstTransitionTo(transitions []StateTransition, states []string) *time.Time {
	for _, t := range transitions {
		if containsIgnoreCase(states, t.ToStatus) {
			return &t.Timestamp
		}
	}
	return nil
}

// FindLastTransitionTo finds when an issue last entered a matching state.
func FindLastTransitionTo(transitions []StateTransition, states []string) *time.Time {
	var result *time.Time
	for _, t := range transitions {
		if containsIgnoreCase(states, t.ToStatus) {
			ts := t.Timestamp
			result = &ts
		}
	}
	return result
}

// FindFirstTransitionToAfter finds when an issue first entered a matching state after a given time.
func FindFirstTransitionToAfter(transitions []StateTransition, states []string, after time.Time) *time.Time {
	for _, t := range transitions {
		if t.Timestamp.After(after) && containsIgnoreCase(states, t.ToStatus) {
			return &t.Timestamp
		}
	}
	return nil
}

// FindLastTransitionToBefore finds when an issue last entered a matching state before a given time.
func FindLastTransitionToBefore(transitions []StateTransition, states []string, before time.Time) *time.Time {
	var result *time.Time
	for _, t := range transitions {
		if t.Timestamp.Before(before) && containsIgnoreCase(states, t.ToStatus) {
			ts := t.Timestamp
			result = &ts
		}
	}
	return result
}

// GetInitialStatus returns the initial status of an issue from its changelog.
// If no transitions exist, returns empty string.
func GetInitialStatus(transitions []StateTransition) string {
	if len(transitions) == 0 {
		return ""
	}
	return transitions[0].FromStatus
}

// GetCurrentStatus returns the current status of an issue from its changelog.
// If no transitions exist, returns empty string.
func GetCurrentStatus(transitions []StateTransition) string {
	if len(transitions) == 0 {
		return ""
	}
	return transitions[len(transitions)-1].ToStatus
}

// TransitionHistory represents the complete status history of an issue.
type TransitionHistory struct {
	IssueKey       string
	Transitions    []StateTransition
	InitialStatus  string
	CurrentStatus  string
	CreatedAt      time.Time
}

// BuildTransitionHistory creates a TransitionHistory from an issue.
func BuildTransitionHistory(issue *jira.Issue) TransitionHistory {
	transitions := ParseTransitions(issue)

	history := TransitionHistory{
		IssueKey:    issue.Key,
		Transitions: transitions,
		CreatedAt:   issue.Fields.Created.Time,
	}

	if len(transitions) > 0 {
		history.InitialStatus = transitions[0].FromStatus
		history.CurrentStatus = transitions[len(transitions)-1].ToStatus
	} else {
		// No transitions means issue is still in its original status
		history.InitialStatus = issue.Fields.Status.Name
		history.CurrentStatus = issue.Fields.Status.Name
	}

	return history
}

// TimeInStatus calculates how long an issue spent in each status.
func TimeInStatus(history TransitionHistory) map[string]time.Duration {
	result := make(map[string]time.Duration)

	if len(history.Transitions) == 0 {
		// No transitions - all time spent in initial status
		result[history.InitialStatus] = time.Since(history.CreatedAt)
		return result
	}

	// Time from creation to first transition
	firstTransition := history.Transitions[0]
	result[firstTransition.FromStatus] = firstTransition.Timestamp.Sub(history.CreatedAt)

	// Time between transitions
	for i := 0; i < len(history.Transitions)-1; i++ {
		current := history.Transitions[i]
		next := history.Transitions[i+1]
		result[current.ToStatus] += next.Timestamp.Sub(current.Timestamp)
	}

	// Time from last transition to now
	lastTransition := history.Transitions[len(history.Transitions)-1]
	result[lastTransition.ToStatus] += time.Since(lastTransition.Timestamp)

	return result
}
