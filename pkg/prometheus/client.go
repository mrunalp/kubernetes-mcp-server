package prometheus

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/containers/kubernetes-mcp-server/pkg/api"
	promapi "github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

const (
	// DefaultQueryTimeout is the default timeout for Prometheus queries
	DefaultQueryTimeout = 30 * time.Second
	// DefaultMetricLookback is the default time range for listing metrics
	DefaultMetricLookback = 1 * time.Hour
	// ServiceAccountTokenPath is the path to the in-cluster service account token
	ServiceAccountTokenPath = "/var/run/secrets/kubernetes.io/serviceaccount/token"
	// ServiceAccountCAPath is the path to the in-cluster CA certificate
	ServiceAccountCAPath = "/var/run/secrets/kubernetes.io/serviceaccount/service-ca.crt"
)

// Client is a Prometheus API client
type Client struct {
	api    promv1.API
	config *Config
}

// RangeQueryResult represents the result of a range query
type RangeQueryResult struct {
	ResultType string         `json:"resultType"`
	Result     []SeriesResult `json:"result"`
	Warnings   []string       `json:"warnings,omitempty"`
}

// SeriesResult represents a single time series result
type SeriesResult struct {
	Metric map[string]string `json:"metric"`
	Values [][]any           `json:"values"`
}

// InstantQueryResult represents the result of an instant query
type InstantQueryResult struct {
	ResultType string         `json:"resultType"`
	Result     []SampleResult `json:"result"`
	Warnings   []string       `json:"warnings,omitempty"`
}

// SampleResult represents a single sample result from an instant query
type SampleResult struct {
	Metric map[string]string `json:"metric"`
	Value  []any             `json:"value"`
}

// NewClient creates a new Prometheus client from tool handler params
func NewClient(configProvider api.ExtendedConfigProvider, restConfig *rest.Config) (*Client, error) {
	cfg, ok := configProvider.GetToolsetConfig("prometheus")
	if !ok {
		return nil, fmt.Errorf("prometheus toolset not configured")
	}

	promConfig, ok := cfg.(*Config)
	if !ok || promConfig == nil {
		return nil, fmt.Errorf("invalid prometheus configuration")
	}

	// Get bearer token based on auth mode
	var bearerToken string
	switch promConfig.AuthMode {
	case AuthModeKubeconfig:
		if restConfig != nil {
			bearerToken = restConfig.BearerToken
		}
	case AuthModeServiceAccount:
		tokenBytes, err := os.ReadFile(ServiceAccountTokenPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read service account token: %w", err)
		}
		bearerToken = string(tokenBytes)
	case AuthModeNone:
		// No authentication
	}

	// Create HTTP transport with TLS config
	transport, err := createTransport(promConfig, bearerToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP transport: %w", err)
	}

	// Create Prometheus API client
	promClient, err := promapi.NewClient(promapi.Config{
		Address:      promConfig.URL,
		RoundTripper: transport,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Prometheus client: %w", err)
	}

	return &Client{
		api:    promv1.NewAPI(promClient),
		config: promConfig,
	}, nil
}

func createTransport(cfg *Config, bearerToken string) (http.RoundTripper, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: cfg.Insecure,
	}

	// Load CA certificate if specified
	if ca := strings.TrimSpace(cfg.CertificateAuthority); ca != "" {
		caPEM, err := os.ReadFile(ca)
		if err != nil {
			klog.Warningf("failed to read CA certificate from %s: %v; proceeding without custom CA", ca, err)
		} else {
			certPool, err := x509.SystemCertPool()
			if err != nil || certPool == nil {
				certPool = x509.NewCertPool()
			}
			if ok := certPool.AppendCertsFromPEM(caPEM); ok {
				tlsConfig.RootCAs = certPool
			} else {
				klog.Warningf("failed to append CA certificate; proceeding without custom CA")
			}
		}
	} else if cfg.AuthMode == AuthModeServiceAccount && !cfg.Insecure {
		// Try to load service account CA for in-cluster
		if caPEM, err := os.ReadFile(ServiceAccountCAPath); err == nil {
			certPool, _ := x509.SystemCertPool()
			if certPool == nil {
				certPool = x509.NewCertPool()
			}
			certPool.AppendCertsFromPEM(caPEM)
			tlsConfig.RootCAs = certPool
		}
	}

	transport := &http.Transport{
		TLSClientConfig: tlsConfig,
	}

	// Wrap transport with bearer token authentication if token is provided
	if bearerToken != "" {
		return &bearerAuthTransport{
			base:  transport,
			token: bearerToken,
		}, nil
	}

	return transport, nil
}

type bearerAuthTransport struct {
	base  http.RoundTripper
	token string
}

func (t *bearerAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	token := strings.TrimSpace(t.token)
	if !strings.HasPrefix(token, "Bearer ") {
		req.Header.Set("Authorization", "Bearer "+token)
	} else {
		req.Header.Set("Authorization", token)
	}
	return t.base.RoundTrip(req)
}

// ListMetrics returns a list of all available metric names in Prometheus
func (c *Client) ListMetrics(ctx context.Context) (string, error) {
	end := time.Now()
	start := end.Add(-DefaultMetricLookback)

	labelValues, warnings, err := c.api.LabelValues(ctx, "__name__", nil, start, end)
	if err != nil {
		return "", fmt.Errorf("failed to list metrics: %w", err)
	}

	metrics := make([]string, len(labelValues))
	for i, v := range labelValues {
		metrics[i] = string(v)
	}

	result := fmt.Sprintf("Available Prometheus metrics (%d total):\n\n", len(metrics))
	for _, m := range metrics {
		result += fmt.Sprintf("- %s\n", m)
	}

	if len(warnings) > 0 {
		result += fmt.Sprintf("\nWarnings: %v\n", warnings)
	}

	return result, nil
}

// ExecuteRangeQuery executes a PromQL range query
func (c *Client) ExecuteRangeQuery(ctx context.Context, query, step, startStr, endStr, durationStr string) (string, error) {
	// Parse step duration
	stepDuration, err := ParseDuration(step)
	if err != nil {
		return "", fmt.Errorf("invalid step format: %w", err)
	}

	var startTime, endTime time.Time

	// Handle "NOW" as end time
	if strings.ToUpper(endStr) == "NOW" {
		endStr = ""
	}

	// Validate parameter combinations
	if startStr != "" && endStr != "" && durationStr != "" {
		return "", fmt.Errorf("cannot specify both start/end and duration parameters")
	}
	if (startStr != "" && endStr == "") || (startStr == "" && endStr != "") {
		return "", fmt.Errorf("both start and end must be provided together")
	}

	// Handle duration-based query (default to 1h if nothing specified)
	if durationStr != "" || (startStr == "" && endStr == "") {
		if durationStr == "" {
			durationStr = "1h"
		}
		duration, err := ParseDuration(durationStr)
		if err != nil {
			return "", fmt.Errorf("invalid duration format: %w", err)
		}
		endTime = time.Now()
		startTime = endTime.Add(-duration)
	} else {
		// Handle explicit start/end times
		startTime, err = ParseTimestamp(startStr)
		if err != nil {
			return "", fmt.Errorf("invalid start time format: %w", err)
		}
		endTime, err = ParseTimestamp(endStr)
		if err != nil {
			return "", fmt.Errorf("invalid end time format: %w", err)
		}
	}

	// Execute the range query
	r := promv1.Range{
		Start: startTime,
		End:   endTime,
		Step:  stepDuration,
	}

	result, warnings, err := c.api.QueryRange(ctx, query, r, promv1.WithTimeout(DefaultQueryTimeout))
	if err != nil {
		return "", fmt.Errorf("failed to execute range query: %w", err)
	}

	// Convert result to structured output
	output := RangeQueryResult{
		ResultType: result.Type().String(),
		Warnings:   warnings,
	}

	if matrix, ok := result.(model.Matrix); ok {
		output.Result = make([]SeriesResult, len(matrix))
		for i, series := range matrix {
			labels := make(map[string]string)
			for k, v := range series.Metric {
				labels[string(k)] = string(v)
			}
			values := make([][]any, len(series.Values))
			for j, sample := range series.Values {
				values[j] = []any{float64(sample.Timestamp) / 1000, sample.Value.String()}
			}
			output.Result[i] = SeriesResult{
				Metric: labels,
				Values: values,
			}
		}
	}

	jsonResult, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}

	return string(jsonResult), nil
}

// ExecuteInstantQuery executes a PromQL instant query
func (c *Client) ExecuteInstantQuery(ctx context.Context, query, evalTimeStr string) (string, error) {
	var evalTime time.Time
	var err error

	if evalTimeStr == "" {
		evalTime = time.Now()
	} else {
		evalTime, err = ParseTimestamp(evalTimeStr)
		if err != nil {
			return "", fmt.Errorf("invalid time format: %w", err)
		}
	}

	result, warnings, err := c.api.Query(ctx, query, evalTime, promv1.WithTimeout(DefaultQueryTimeout))
	if err != nil {
		return "", fmt.Errorf("failed to execute instant query: %w", err)
	}

	// Convert result to structured output
	output := InstantQueryResult{
		ResultType: result.Type().String(),
		Warnings:   warnings,
	}

	switch v := result.(type) {
	case model.Vector:
		output.Result = make([]SampleResult, len(v))
		for i, sample := range v {
			labels := make(map[string]string)
			for k, val := range sample.Metric {
				labels[string(k)] = string(val)
			}
			output.Result[i] = SampleResult{
				Metric: labels,
				Value:  []any{float64(sample.Timestamp) / 1000, sample.Value.String()},
			}
		}
	case *model.Scalar:
		output.Result = []SampleResult{{
			Metric: map[string]string{},
			Value:  []any{float64(v.Timestamp) / 1000, v.Value.String()},
		}}
	}

	jsonResult, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}

	return string(jsonResult), nil
}
