package tools

import (
	"github.com/google/jsonschema-go/jsonschema"
	"k8s.io/utils/ptr"

	"github.com/containers/kubernetes-mcp-server/pkg/api"
	promclient "github.com/containers/kubernetes-mcp-server/pkg/prometheus"
	"github.com/containers/kubernetes-mcp-server/pkg/toolsets/prometheus/internal/defaults"
)

func InitRangeQuery() []api.ServerTool {
	name := defaults.ToolsetName() + "_execute_range_query"
	return []api.ServerTool{{
		Tool: api.Tool{
			Name: name,
			Description: `Executes a PromQL range query against Prometheus. Returns time-series data over a specified time range.

Time specification options:
- For current data: Use only 'duration' parameter (e.g., '1h' for last hour). Set 'end' to 'NOW' or leave empty.
- For historical data: Use explicit 'start' and 'end' timestamps (RFC3339 or Unix format).

Examples:
- Last hour of data: query="up", step="15s", duration="1h"
- Specific time range: query="up", step="1m", start="2024-01-15T10:00:00Z", end="2024-01-15T11:00:00Z"`,
			InputSchema: &jsonschema.Schema{
				Type: "object",
				Properties: map[string]*jsonschema.Schema{
					"query": {
						Type:        "string",
						Description: "The PromQL query string to execute",
					},
					"step": {
						Type:        "string",
						Description: "Resolution step width (e.g., '15s', '1m', '5m'). Determines the granularity of the returned data.",
					},
					"start": {
						Type:        "string",
						Description: "Start time as RFC3339 (e.g., '2024-01-15T10:00:00Z') or Unix timestamp. Optional if using duration.",
					},
					"end": {
						Type:        "string",
						Description: "End time as RFC3339, Unix timestamp, or 'NOW' for current time. Optional if using duration.",
					},
					"duration": {
						Type:        "string",
						Description: "Lookback duration from current time (e.g., '1h', '30m', '6h', '1d'). Alternative to start/end. Defaults to '1h' if nothing specified.",
					},
				},
				Required: []string{"query", "step"},
			},
			Annotations: api.ToolAnnotations{
				Title:           "Execute Prometheus Range Query",
				ReadOnlyHint:    ptr.To(true),
				DestructiveHint: ptr.To(false),
				IdempotentHint:  ptr.To(true),
				OpenWorldHint:   ptr.To(true),
			},
		},
		Handler: rangeQueryHandler,
	}}
}

func rangeQueryHandler(params api.ToolHandlerParams) (*api.ToolCallResult, error) {
	query, err := api.RequiredString(params, "query")
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	step, err := api.RequiredString(params, "step")
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	start := api.OptionalString(params, "start", "")
	end := api.OptionalString(params, "end", "")
	duration := api.OptionalString(params, "duration", "")

	client, err := promclient.NewClient(params, params.RESTConfig())
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	result, err := client.ExecuteRangeQuery(params.Context, query, step, start, end, duration)
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	return api.NewToolCallResult(result, nil), nil
}
