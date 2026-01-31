package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	maxIssueResults = 100
)

// SearchOptions for issue search.
type SearchOptions struct {
	StartAt    int
	MaxResults int      // default 50, max 100
	Fields     []string // fields to return
	Expand     []string // e.g., ["changelog"]
}

// IssueOptions for single issue retrieval.
type IssueOptions struct {
	Fields []string
	Expand []string
}

// SearchIssues searches issues using JQL.
func (c *Client) SearchIssues(ctx context.Context, jql string, opts *SearchOptions) (*IssueSearchResult, error) {
	if opts == nil {
		opts = &SearchOptions{}
	}

	params := url.Values{}
	params.Set("jql", jql)
	params.Set("startAt", strconv.Itoa(opts.StartAt))

	maxResults := opts.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}
	if maxResults > maxIssueResults {
		maxResults = maxIssueResults
	}
	params.Set("maxResults", strconv.Itoa(maxResults))

	if len(opts.Fields) > 0 {
		params.Set("fields", strings.Join(opts.Fields, ","))
	}
	if len(opts.Expand) > 0 {
		params.Set("expand", strings.Join(opts.Expand, ","))
	}

	path := "/rest/api/3/search?" + params.Encode()

	var result IssueSearchResult
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SearchAllIssues retrieves all matching issues with automatic pagination.
func (c *Client) SearchAllIssues(ctx context.Context, jql string, opts *SearchOptions) ([]Issue, error) {
	if opts == nil {
		opts = &SearchOptions{}
	}

	// Ensure changelog is included for lead time calculations
	if !containsString(opts.Expand, "changelog") {
		opts.Expand = append(opts.Expand, "changelog")
	}

	var allIssues []Issue
	startAt := 0

	for {
		searchOpts := &SearchOptions{
			StartAt:    startAt,
			MaxResults: maxIssueResults,
			Fields:     opts.Fields,
			Expand:     opts.Expand,
		}

		result, err := c.SearchIssues(ctx, jql, searchOpts)
		if err != nil {
			return nil, err
		}

		allIssues = append(allIssues, result.Issues...)

		if startAt+len(result.Issues) >= result.Total {
			break
		}

		startAt += len(result.Issues)
	}

	return allIssues, nil
}

// GetIssue retrieves a single issue by key or ID.
func (c *Client) GetIssue(ctx context.Context, issueKeyOrID string, opts *IssueOptions) (*Issue, error) {
	if opts == nil {
		opts = &IssueOptions{}
	}

	params := url.Values{}
	if len(opts.Fields) > 0 {
		params.Set("fields", strings.Join(opts.Fields, ","))
	}
	if len(opts.Expand) > 0 {
		params.Set("expand", strings.Join(opts.Expand, ","))
	}

	path := "/rest/api/3/issue/" + url.PathEscape(issueKeyOrID)
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var issue Issue
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &issue); err != nil {
		return nil, err
	}

	return &issue, nil
}

// GetIssueWithChangelog retrieves an issue with its full changelog.
func (c *Client) GetIssueWithChangelog(ctx context.Context, issueKeyOrID string) (*Issue, error) {
	return c.GetIssue(ctx, issueKeyOrID, &IssueOptions{
		Expand: []string{"changelog"},
	})
}

// containsString checks if a slice contains a string.
func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
