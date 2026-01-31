package jira

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ProjectSearchOptions for project listing.
type ProjectSearchOptions struct {
	StartAt    int
	MaxResults int      // default 50, max 50
	Keys       []string // filter by project keys
	Query      string   // search query
	OrderBy    string   // field to order by
}

// GetProjects retrieves projects with pagination.
func (c *Client) GetProjects(ctx context.Context, opts *ProjectSearchOptions) (*ProjectSearchResult, error) {
	if opts == nil {
		opts = &ProjectSearchOptions{}
	}

	params := url.Values{}
	params.Set("startAt", strconv.Itoa(opts.StartAt))

	maxResults := opts.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}
	if maxResults > 50 {
		maxResults = 50 // Jira API limit
	}
	params.Set("maxResults", strconv.Itoa(maxResults))

	if opts.Query != "" {
		params.Set("query", opts.Query)
	}
	if opts.OrderBy != "" {
		params.Set("orderBy", opts.OrderBy)
	}
	for _, key := range opts.Keys {
		params.Add("keys", key)
	}

	path := "/rest/api/3/project/search?" + params.Encode()

	var result ProjectSearchResult
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetAllProjects retrieves all projects with automatic pagination.
func (c *Client) GetAllProjects(ctx context.Context) ([]Project, error) {
	var allProjects []Project
	startAt := 0

	for {
		result, err := c.GetProjects(ctx, &ProjectSearchOptions{
			StartAt:    startAt,
			MaxResults: defaultMaxResults,
		})
		if err != nil {
			return nil, err
		}

		allProjects = append(allProjects, result.Values...)

		if result.IsLast || len(result.Values) == 0 {
			break
		}

		startAt += len(result.Values)
	}

	return allProjects, nil
}

// GetProjectsByKeys retrieves specific projects by their keys.
func (c *Client) GetProjectsByKeys(ctx context.Context, keys []string) ([]Project, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	result, err := c.GetProjects(ctx, &ProjectSearchOptions{
		Keys:       keys,
		MaxResults: len(keys),
	})
	if err != nil {
		return nil, err
	}

	return result.Values, nil
}
