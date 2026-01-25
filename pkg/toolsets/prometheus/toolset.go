package prometheus

import (
	"slices"

	"github.com/containers/kubernetes-mcp-server/pkg/api"
	"github.com/containers/kubernetes-mcp-server/pkg/toolsets"
	"github.com/containers/kubernetes-mcp-server/pkg/toolsets/prometheus/internal/defaults"
	prometheusTools "github.com/containers/kubernetes-mcp-server/pkg/toolsets/prometheus/tools"
)

type Toolset struct{}

var _ api.Toolset = (*Toolset)(nil)

func (t *Toolset) GetName() string {
	return defaults.ToolsetName()
}

func (t *Toolset) GetDescription() string {
	return defaults.ToolsetDescription()
}

func (t *Toolset) GetTools(_ api.Openshift) []api.ServerTool {
	return slices.Concat(
		prometheusTools.InitListMetrics(),
		prometheusTools.InitRangeQuery(),
		prometheusTools.InitInstantQuery(),
	)
}

func (t *Toolset) GetPrompts() []api.ServerPrompt {
	// Prometheus toolset does not provide prompts
	return nil
}

func init() {
	toolsets.Register(&Toolset{})
}
