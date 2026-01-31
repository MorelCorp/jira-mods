# jira-mods

Go modules for Jira integration and lead time metrics computation.

## Features

- **Jira API Client** - Connect to Jira Cloud using Basic Auth (email + API token)
- **Project Management** - List and filter Jira projects
- **Lead Time Calculation** - Calculate time from state A to state B (e.g., "In Progress" to "Done")
- **Statistical Metrics** - Average, median, P90, P95, standard deviation, quartiles
- **Rolling Windows** - Calculate metrics over configurable time windows
- **Multi-Project Support** - Analyze multiple projects simultaneously

## Installation

```bash
go get github.com/MorelCorp/jira-mods
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    jiramods "github.com/MorelCorp/jira-mods"
    "github.com/MorelCorp/jira-mods/pkg/metrics"
)

func main() {
    // Create analyzer
    analyzer, err := jiramods.New(jiramods.Config{
        JiraBaseURL:  os.Getenv("JIRA_BASE_URL"),  // e.g., "https://yourcompany.atlassian.net"
        JiraEmail:    os.Getenv("JIRA_EMAIL"),
        JiraAPIToken: os.Getenv("JIRA_API_TOKEN"), // From id.atlassian.com/manage/api-tokens
    })
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // Quick analysis
    result, err := analyzer.QuickAnalysis(ctx, []string{"PROJ"}, "In Progress", "Done")
    if err != nil {
        panic(err)
    }

    fmt.Printf("Median Lead Time: %v\n", result.Overall.Median.Round(time.Hour))
    fmt.Printf("P90: %v\n", result.Overall.P90.Round(time.Hour))
}
```

## Detailed Usage

### Full Analysis with Options

```go
ninetyDaysAgo := time.Now().AddDate(0, 0, -90)

result, err := analyzer.Analyze(ctx, jiramods.AnalysisOptions{
    // Multiple projects
    Projects: []string{"PROJ1", "PROJ2"},

    // Support multiple state names
    StartStates: []string{"In Progress", "In Development"},
    EndStates:   []string{"Done", "Closed"},

    // Date range filter
    StartDate: &ninetyDaysAgo,

    // Rolling windows (30-day windows, weekly steps)
    RollingWindow: &metrics.WindowConfig{
        Size: 30 * 24 * time.Hour,
        Step: 7 * 24 * time.Hour,
    },

    // Exclude issue types
    ExcludedIssueTypes: []string{"Epic", "Sub-task"},

    // Additional JQL
    AdditionalJQL: "labels = backend",
})
```

### Available Metrics

```go
// Overall statistics
result.Overall.Average  // Mean lead time
result.Overall.Median   // Median (P50)
result.Overall.P90      // 90th percentile
result.Overall.P95      // 95th percentile
result.Overall.Min      // Minimum
result.Overall.Max      // Maximum
result.Overall.StdDev   // Standard deviation

// Additional metrics via calculator
calc := analyzer.MetricsCalculator()
q1, q2, q3 := calc.Quartiles(result.LeadTimes)
iqr := calc.InterquartileRange(result.LeadTimes)
cv := calc.CoefficientOfVariation(result.LeadTimes)
p80 := calc.Percentile(result.LeadTimes, 80)
```

### Rolling Windows

```go
// Access rolling window results
if result.Rolling != nil {
    for _, w := range result.Rolling.Windows {
        fmt.Printf("%s - %s: median=%v (n=%d)\n",
            w.WindowStart.Format("2006-01-02"),
            w.WindowEnd.Format("2006-01-02"),
            w.Statistics.Median.Round(time.Hour),
            w.SampleSize,
        )
    }

    // Trend direction
    fmt.Printf("Trend: %s\n", result.Trend) // "up", "down", "stable", "unknown"
}
```

### Direct Jira API Access

```go
// List projects
projects, _ := analyzer.GetProjects(ctx)

// Direct client access for advanced use
client := analyzer.JiraClient()
issues, _ := client.SearchAllIssues(ctx, "project = PROJ AND status = Done", nil)
```

## Module Structure

```
jira-mods/
├── analyzer.go              # High-level facade
├── pkg/
│   ├── jira/               # Jira API client
│   │   ├── client.go       # HTTP client with Basic Auth
│   │   ├── types.go        # API response types
│   │   ├── projects.go     # Project operations
│   │   └── issues.go       # Issue search with changelog
│   │
│   ├── leadtime/           # Lead time calculation
│   │   ├── calculator.go   # Lead time computation
│   │   ├── transitions.go  # Changelog parsing
│   │   └── types.go        # Domain types
│   │
│   └── metrics/            # Statistics
│       ├── statistics.go   # Statistical calculations
│       ├── window.go       # Rolling windows
│       └── types.go        # Metric types
│
└── examples/
    └── basic/main.go       # Usage example
```

## Authentication

This library uses Basic Authentication with API tokens (no OAuth app required):

1. Generate an API token at [id.atlassian.com/manage/api-tokens](https://id.atlassian.com/manage/api-tokens)
2. Use your Atlassian account email and the generated token

```go
jiramods.Config{
    JiraBaseURL:  "https://yourcompany.atlassian.net",
    JiraEmail:    "you@example.com",
    JiraAPIToken: "your-api-token",
}
```

## Environment Variables

```bash
export JIRA_BASE_URL="https://yourcompany.atlassian.net"
export JIRA_EMAIL="you@example.com"
export JIRA_API_TOKEN="your-api-token"
```

## Testing

```bash
go test ./...
```

## License

MIT
