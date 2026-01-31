// Package jira provides a client for the Jira REST API.
package jira

import "time"

// Config holds Jira connection configuration.
type Config struct {
	BaseURL  string        // e.g., "https://yourcompany.atlassian.net"
	Email    string        // User email for Basic Auth
	APIToken string        // API token (NOT password)
	Timeout  time.Duration // HTTP timeout (default: 30s)
}

// Project represents a Jira project.
type Project struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	ProjectType string `json:"projectTypeKey"`
	Self        string `json:"self"`
}

// ProjectSearchResult is paginated project response.
type ProjectSearchResult struct {
	Values     []Project `json:"values"`
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	IsLast     bool      `json:"isLast"`
}

// Issue represents a Jira issue with changelog.
type Issue struct {
	ID        string      `json:"id"`
	Key       string      `json:"key"`
	Self      string      `json:"self"`
	Fields    IssueFields `json:"fields"`
	Changelog *Changelog  `json:"changelog,omitempty"`
}

// IssueFields contains issue field data.
type IssueFields struct {
	Summary   string     `json:"summary"`
	Status    Status     `json:"status"`
	Project   Project    `json:"project"`
	Created   CustomTime `json:"created"`
	Updated   CustomTime `json:"updated"`
	IssueType IssueType  `json:"issuetype"`
	Assignee  *User      `json:"assignee,omitempty"`
	Reporter  *User      `json:"reporter,omitempty"`
}

// Status represents issue status.
type Status struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Self           string         `json:"self"`
	StatusCategory StatusCategory `json:"statusCategory"`
}

// StatusCategory for grouping statuses (To Do, In Progress, Done).
type StatusCategory struct {
	ID   int    `json:"id"`
	Key  string `json:"key"` // "new", "indeterminate", "done"
	Name string `json:"name"`
}

// IssueType represents the type of issue.
type IssueType struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Subtask     bool   `json:"subtask"`
}

// User represents a Jira user.
type User struct {
	AccountID    string `json:"accountId"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress,omitempty"`
	Active       bool   `json:"active"`
}

// Changelog contains issue history.
type Changelog struct {
	StartAt    int            `json:"startAt"`
	MaxResults int            `json:"maxResults"`
	Total      int            `json:"total"`
	Histories  []HistoryEntry `json:"histories"`
}

// HistoryEntry is a single changelog entry.
type HistoryEntry struct {
	ID      string       `json:"id"`
	Author  User         `json:"author"`
	Created CustomTime   `json:"created"`
	Items   []ChangeItem `json:"items"`
}

// ChangeItem represents a single field change.
type ChangeItem struct {
	Field      string `json:"field"`
	FieldType  string `json:"fieldtype"`
	From       string `json:"from"`
	FromString string `json:"fromString"`
	To         string `json:"to"`
	ToString   string `json:"toString"`
}

// IssueSearchResult is paginated issue search response.
type IssueSearchResult struct {
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	Issues     []Issue `json:"issues"`
}

// Board represents an Agile board.
type Board struct {
	ID       int           `json:"id"`
	Name     string        `json:"name"`
	Type     string        `json:"type"` // "kanban" or "scrum"
	Self     string        `json:"self"`
	Location BoardLocation `json:"location"`
}

// BoardLocation contains board location info.
type BoardLocation struct {
	ProjectID   int    `json:"projectId"`
	ProjectKey  string `json:"projectKey"`
	ProjectName string `json:"projectName"`
}

// BoardSearchResult is paginated board response.
type BoardSearchResult struct {
	Values     []Board `json:"values"`
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	IsLast     bool    `json:"isLast"`
}

// BoardConfiguration contains board column/status mapping.
type BoardConfiguration struct {
	ID           int                 `json:"id"`
	Name         string              `json:"name"`
	ColumnConfig ColumnConfiguration `json:"columnConfig"`
}

// ColumnConfiguration defines board columns.
type ColumnConfiguration struct {
	Columns []Column `json:"columns"`
}

// Column represents a Kanban board column.
type Column struct {
	Name     string         `json:"name"`
	Statuses []ColumnStatus `json:"statuses"`
}

// ColumnStatus maps status to column.
type ColumnStatus struct {
	ID   string `json:"id"`
	Self string `json:"self"`
}

// CustomTime handles Jira's ISO8601 time format.
type CustomTime struct {
	time.Time
}

// UnmarshalJSON parses Jira's time format.
func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	if s == "null" || s == `""` {
		return nil
	}
	// Remove quotes
	s = s[1 : len(s)-1]

	// Try multiple formats Jira might return
	formats := []string{
		"2006-01-02T15:04:05.000-0700",
		"2006-01-02T15:04:05.000Z",
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
	}

	var err error
	for _, format := range formats {
		ct.Time, err = time.Parse(format, s)
		if err == nil {
			return nil
		}
	}
	return err
}

// MarshalJSON formats time for JSON.
func (ct CustomTime) MarshalJSON() ([]byte, error) {
	if ct.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + ct.Format("2006-01-02T15:04:05.000-0700") + `"`), nil
}

// APIError represents a Jira API error response.
type APIError struct {
	ErrorMessages []string          `json:"errorMessages"`
	Errors        map[string]string `json:"errors"`
	StatusCode    int               `json:"-"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if len(e.ErrorMessages) > 0 {
		return e.ErrorMessages[0]
	}
	for _, msg := range e.Errors {
		return msg
	}
	return "unknown Jira API error"
}
