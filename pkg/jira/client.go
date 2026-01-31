package jira

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout    = 30 * time.Second
	defaultMaxResults = 50
)

// Client is the Jira API client.
type Client struct {
	config     Config
	httpClient *http.Client
}

// New creates a new Jira client.
func New(config Config) (*Client, error) {
	if config.BaseURL == "" {
		return nil, errors.New("jira: BaseURL is required")
	}
	if config.Email == "" {
		return nil, errors.New("jira: Email is required")
	}
	if config.APIToken == "" {
		return nil, errors.New("jira: APIToken is required")
	}

	if config.Timeout == 0 {
		config.Timeout = defaultTimeout
	}

	// Ensure BaseURL doesn't have trailing slash
	config.BaseURL = strings.TrimSuffix(config.BaseURL, "/")

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}, nil
}

// doRequest performs an authenticated HTTP request.
func (c *Client) doRequest(ctx context.Context, method, path string, body io.Reader, result interface{}) error {
	url := c.config.BaseURL + path

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("jira: failed to create request: %w", err)
	}

	// Basic Auth: base64(email:api_token)
	auth := base64.StdEncoding.EncodeToString(
		[]byte(c.config.Email + ":" + c.config.APIToken),
	)
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("jira: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return c.parseError(resp)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("jira: failed to decode response: %w", err)
		}
	}

	return nil
}

// parseError extracts error information from a failed response.
func (c *Client) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
	}

	if len(body) > 0 {
		if err := json.Unmarshal(body, apiErr); err != nil {
			// If we can't parse the error, return the raw body
			apiErr.ErrorMessages = []string{string(body)}
		}
	}

	if len(apiErr.ErrorMessages) == 0 && len(apiErr.Errors) == 0 {
		apiErr.ErrorMessages = []string{fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status)}
	}

	return apiErr
}

// BaseURL returns the configured base URL.
func (c *Client) BaseURL() string {
	return c.config.BaseURL
}
