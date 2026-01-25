package tools

import (
	"github.com/google/jsonschema-go/jsonschema"
	"k8s.io/utils/ptr"

	"github.com/containers/kubernetes-mcp-server/pkg/api"
	promclient "github.com/containers/kubernetes-mcp-server/pkg/prometheus"
	"github.com/containers/kubernetes-mcp-server/pkg/toolsets/prometheus/internal/defaults"
)

func InitListMetrics() []api.ServerTool {
	name := defaults.ToolsetName() + "_list_metrics"
	return []api.ServerTool{{
		Tool: api.Tool{
			Name:        name,
			Description: "Lists all available metric names from Prometheus. Use this to discover what metrics are available for querying before executing PromQL queries.",
			InputSchema: &jsonschema.Schema{
				Type:       "object",
				Properties: map[string]*jsonschema.Schema{},
			},
			Annotations: api.ToolAnnotations{
				Title:           "List Prometheus Metrics",
				ReadOnlyHint:    ptr.To(true),
				DestructiveHint: ptr.To(false),
				IdempotentHint:  ptr.To(true),
				OpenWorldHint:   ptr.To(true),
			},
		},
		Handler: listMetricsHandler,
	}}
}

func listMetricsHandler(params api.ToolHandlerParams) (*api.ToolCallResult, error) {
	client, err := promclient.NewClient(params, params.RESTConfig())
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	result, err := client.ListMetrics(params.Context)
	if err != nil {
		return api.NewToolCallResult("", err), nil
	}

	return api.NewToolCallResult(result, nil), nil
}
