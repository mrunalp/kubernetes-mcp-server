package tools

import (
	"github.com/google/jsonschema-go/jsonschema"
	"k8s.io/utils/ptr"

	"github.com/containers/kubernetes-mcp-server/pkg/api"
	promclient "github.com/containers/kubernetes-mcp-server/pkg/prometheus"
	"github.com/containers/kubernetes-mcp-server/pkg/toolsets/prometheus/internal/defaults"
)

func InitInstantQuery() []api.ServerTool {
	name := defaults.ToolsetName() + "_execute_instant_query"
	return []api.ServerTool{{
		Tool: api.Tool{
			Name: name,
			Description: `Executes a PromQL instant query against Prometheus. Returns the current value(s) at a single point in time.

Use this for real-time monitoring queries where you need the current state rather than historical time-series data.

Examples:
- Current value: query="up"
- With aggregation: query="sum(rate(http_requests_total[5m])) by (service)"
- At specific time: query="up", time="2024-01-15T10:00:00Z"`,
			InputSchema: &jsonschema.Schema{
				Type: "object",
				Properties: map[string]*jsonschema.Schema{
					"query": {
						Type:        "string",
						Description: "The PromQL query string to execute",
					},
					"time": {
						Type:        "string",
						Description: "Evaluation time as RFC3339 (e.g., '2024-01-15T10:00:00Z') or Unix timestamp. Optional, defaults to current time.",
					},
				},
				Required: []string{"query"},
			},
			Annotations: api.ToolAnnotations{
				Title:           "Execute Prometheus Instant Query",
				ReadOnlyHint:    ptr.To(true),
				DestructiveHint: ptr.To(false),
				IdempotentHint:  ptr.To(true),
				OpenWorldHint:   ptr.To(true),
			},
		},
		Handler: instantQueryHandler,
	}}
}

func instantQueryHandler(params api.ToolHandlerParams) (*api.ToolCallResult, error) {
	query, err := api.RequiredString(params, "query")
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	evalTime := api.OptionalString(params, "time", "")

	client, err := promclient.NewClient(params, params.RESTConfig())
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	result, err := client.ExecuteInstantQuery(params.Context, query, evalTime)
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	return api.NewToolCallResult(result, nil), nil
}
