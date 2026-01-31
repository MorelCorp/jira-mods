package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				BaseURL:  "https://example.atlassian.net",
				Email:    "user@example.com",
				APIToken: "token123",
			},
			wantErr: false,
		},
		{
			name: "missing base URL",
			config: Config{
				Email:    "user@example.com",
				APIToken: "token123",
			},
			wantErr: true,
		},
		{
			name: "missing email",
			config: Config{
				BaseURL:  "https://example.atlassian.net",
				APIToken: "token123",
			},
			wantErr: true,
		},
		{
			name: "missing API token",
			config: Config{
				BaseURL: "https://example.atlassian.net",
				Email:   "user@example.com",
			},
			wantErr: true,
		},
		{
			name: "trailing slash removed",
			config: Config{
				BaseURL:  "https://example.atlassian.net/",
				Email:    "user@example.com",
				APIToken: "token123",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("New() returned nil client")
			}
		})
	}
}

func TestClient_doRequest(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header
		auth := r.Header.Get("Authorization")
		if auth == "" {
			t.Error("Missing Authorization header")
		}

		// Verify content type
		if r.Header.Get("Accept") != "application/json" {
			t.Error("Missing Accept header")
		}

		// Return mock response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	client, err := New(Config{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "test-token",
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	var result map[string]string
	err = client.doRequest(context.Background(), http.MethodGet, "/test", nil, &result)
	if err != nil {
		t.Errorf("doRequest() error = %v", err)
	}

	if result["status"] != "ok" {
		t.Errorf("doRequest() got status = %v, want ok", result["status"])
	}
}

func TestClient_parseError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"errorMessages": []string{"Invalid JQL query"},
		})
	}))
	defer server.Close()

	client, _ := New(Config{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "test-token",
	})

	var result interface{}
	err := client.doRequest(context.Background(), http.MethodGet, "/test", nil, &result)
	if err == nil {
		t.Error("Expected error for 400 response")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Error("Expected APIError type")
		return
	}

	if len(apiErr.ErrorMessages) == 0 || apiErr.ErrorMessages[0] != "Invalid JQL query" {
		t.Errorf("Expected 'Invalid JQL query' error, got %v", apiErr.ErrorMessages)
	}
}

func TestCustomTime_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantErr bool
	}{
		{
			name:  "standard format",
			input: `"2024-01-15T10:30:00.000+0000"`,
			want:  time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		},
		{
			name:  "with timezone",
			input: `"2024-01-15T10:30:00.000-0500"`,
			want:  time.Date(2024, 1, 15, 15, 30, 0, 0, time.UTC),
		},
		{
			name:  "null value",
			input: `null`,
			want:  time.Time{},
		},
		{
			name:  "empty string",
			input: `""`,
			want:  time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ct CustomTime
			err := ct.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !ct.Time.Equal(tt.want) {
				t.Errorf("UnmarshalJSON() got = %v, want %v", ct.Time, tt.want)
			}
		})
	}
}
