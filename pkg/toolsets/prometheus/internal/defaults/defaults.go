package defaults

const (
	DefaultToolsetName        = "prometheus"
	DefaultToolsetDescription = "Tools for querying Prometheus metrics. Supports listing available metrics and executing PromQL queries (range and instant)."
)

func ToolsetName() string {
	overrideName := ToolsetNameOverride()
	if overrideName != "" {
		return overrideName
	}
	return DefaultToolsetName
}

func ToolsetDescription() string {
	overrideDescription := ToolsetDescriptionOverride()
	if overrideDescription != "" {
		return overrideDescription
	}
	return DefaultToolsetDescription
}
