package leadtime

import (
	"testing"
	"time"

	"github.com/MorelCorp/jira-mods/pkg/jira"
)

func TestParseTransitions(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	issue := &jira.Issue{
		Key: "TEST-1",
		Changelog: &jira.Changelog{
			Histories: []jira.HistoryEntry{
				{
					ID:      "1",
					Created: jira.CustomTime{Time: baseTime.Add(2 * time.Hour)},
					Items: []jira.ChangeItem{
						{Field: "status", FromString: "In Progress", ToString: "Done"},
					},
				},
				{
					ID:      "2",
					Created: jira.CustomTime{Time: baseTime},
					Items: []jira.ChangeItem{
						{Field: "status", FromString: "To Do", ToString: "In Progress"},
					},
				},
			},
		},
	}

	transitions := ParseTransitions(issue)

	if len(transitions) != 2 {
		t.Fatalf("Expected 2 transitions, got %d", len(transitions))
	}

	// Should be sorted chronologically
	if transitions[0].FromStatus != "To Do" {
		t.Errorf("First transition should be from 'To Do', got '%s'", transitions[0].FromStatus)
	}
	if transitions[1].FromStatus != "In Progress" {
		t.Errorf("Second transition should be from 'In Progress', got '%s'", transitions[1].FromStatus)
	}
}

func TestFindFirstTransitionTo(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	transitions := []StateTransition{
		{IssueKey: "TEST-1", FromStatus: "To Do", ToStatus: "In Progress", Timestamp: baseTime},
		{IssueKey: "TEST-1", FromStatus: "In Progress", ToStatus: "Done", Timestamp: baseTime.Add(time.Hour)},
		{IssueKey: "TEST-1", FromStatus: "Done", ToStatus: "In Progress", Timestamp: baseTime.Add(2 * time.Hour)},
		{IssueKey: "TEST-1", FromStatus: "In Progress", ToStatus: "Done", Timestamp: baseTime.Add(3 * time.Hour)},
	}

	// Find first transition to Done
	result := FindFirstTransitionTo(transitions, []string{"Done"})
	if result == nil {
		t.Fatal("Expected to find transition to Done")
	}
	if !result.Equal(baseTime.Add(time.Hour)) {
		t.Errorf("Expected first Done at +1h, got %v", result)
	}

	// Find non-existent state
	result = FindFirstTransitionTo(transitions, []string{"Closed"})
	if result != nil {
		t.Error("Should not find transition to Closed")
	}

	// Case-insensitive match
	result = FindFirstTransitionTo(transitions, []string{"done"})
	if result == nil {
		t.Error("Case-insensitive match should work")
	}
}

func TestFindLastTransitionTo(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	transitions := []StateTransition{
		{IssueKey: "TEST-1", FromStatus: "To Do", ToStatus: "In Progress", Timestamp: baseTime},
		{IssueKey: "TEST-1", FromStatus: "In Progress", ToStatus: "Done", Timestamp: baseTime.Add(time.Hour)},
		{IssueKey: "TEST-1", FromStatus: "Done", ToStatus: "In Progress", Timestamp: baseTime.Add(2 * time.Hour)},
		{IssueKey: "TEST-1", FromStatus: "In Progress", ToStatus: "Done", Timestamp: baseTime.Add(3 * time.Hour)},
	}

	// Find last transition to Done
	result := FindLastTransitionTo(transitions, []string{"Done"})
	if result == nil {
		t.Fatal("Expected to find transition to Done")
	}
	if !result.Equal(baseTime.Add(3 * time.Hour)) {
		t.Errorf("Expected last Done at +3h, got %v", result)
	}
}

func TestBuildTransitionHistory(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	issue := &jira.Issue{
		Key: "TEST-1",
		Fields: jira.IssueFields{
			Created: jira.CustomTime{Time: baseTime},
			Status:  jira.Status{Name: "Done"},
		},
		Changelog: &jira.Changelog{
			Histories: []jira.HistoryEntry{
				{
					Created: jira.CustomTime{Time: baseTime.Add(time.Hour)},
					Items: []jira.ChangeItem{
						{Field: "status", FromString: "To Do", ToString: "In Progress"},
					},
				},
				{
					Created: jira.CustomTime{Time: baseTime.Add(2 * time.Hour)},
					Items: []jira.ChangeItem{
						{Field: "status", FromString: "In Progress", ToString: "Done"},
					},
				},
			},
		},
	}

	history := BuildTransitionHistory(issue)

	if history.IssueKey != "TEST-1" {
		t.Errorf("Expected issue key TEST-1, got %s", history.IssueKey)
	}
	if history.InitialStatus != "To Do" {
		t.Errorf("Expected initial status 'To Do', got '%s'", history.InitialStatus)
	}
	if history.CurrentStatus != "Done" {
		t.Errorf("Expected current status 'Done', got '%s'", history.CurrentStatus)
	}
	if len(history.Transitions) != 2 {
		t.Errorf("Expected 2 transitions, got %d", len(history.Transitions))
	}
}

func TestTimeInStatus(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	history := TransitionHistory{
		IssueKey:  "TEST-1",
		CreatedAt: baseTime,
		Transitions: []StateTransition{
			{FromStatus: "To Do", ToStatus: "In Progress", Timestamp: baseTime.Add(time.Hour)},
			{FromStatus: "In Progress", ToStatus: "Done", Timestamp: baseTime.Add(3 * time.Hour)},
		},
		InitialStatus: "To Do",
		CurrentStatus: "Done",
	}

	result := TimeInStatus(history)

	// To Do: 1 hour (from creation to first transition)
	if result["To Do"] != time.Hour {
		t.Errorf("Expected 1h in To Do, got %v", result["To Do"])
	}

	// In Progress: 2 hours (from first transition to second)
	if result["In Progress"] != 2*time.Hour {
		t.Errorf("Expected 2h in In Progress, got %v", result["In Progress"])
	}
}

func TestStateConfig(t *testing.T) {
	config := NewStateConfig("In Progress", "Done")

	if !config.MatchesStart("In Progress") {
		t.Error("Should match 'In Progress' as start state")
	}
	if !config.MatchesStart("in progress") {
		t.Error("Should match case-insensitively")
	}
	if config.MatchesStart("Done") {
		t.Error("Should not match 'Done' as start state")
	}

	if !config.MatchesEnd("Done") {
		t.Error("Should match 'Done' as end state")
	}
}
