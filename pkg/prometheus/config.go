package prometheus

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/containers/kubernetes-mcp-server/pkg/api"
	"github.com/containers/kubernetes-mcp-server/pkg/config"
)

const (
	// AuthModeKubeconfig uses bearer token from kubeconfig/rest.Config
	AuthModeKubeconfig = "kubeconfig"
	// AuthModeServiceAccount uses the in-cluster service account token
	AuthModeServiceAccount = "serviceaccount"
	// AuthModeNone uses no authentication (for local/development Prometheus)
	AuthModeNone = "none"
)

// Config holds Prometheus toolset configuration
type Config struct {
	URL                  string `toml:"url"`
	AuthMode             string `toml:"auth_mode,omitempty"`
	Insecure             bool   `toml:"insecure,omitempty"`
	CertificateAuthority string `toml:"certificate_authority,omitempty"`
}

var _ api.ExtendedConfig = (*Config)(nil)

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("prometheus config is nil")
	}
	if c.URL == "" {
		return errors.New("url is required")
	}
	if u, err := url.Parse(c.URL); err != nil || u.Scheme == "" || u.Host == "" {
		return errors.New("url must be a valid URL")
	}

	// Validate auth_mode - default to kubeconfig if not specified
	if c.AuthMode == "" {
		c.AuthMode = AuthModeKubeconfig
	}
	validModes := map[string]bool{
		AuthModeKubeconfig:     true,
		AuthModeServiceAccount: true,
		AuthModeNone:           true,
	}
	if !validModes[c.AuthMode] {
		return fmt.Errorf("auth_mode must be one of: %s, %s, %s",
			AuthModeKubeconfig, AuthModeServiceAccount, AuthModeNone)
	}

	// Validate that certificate_authority is a valid file if specified
	if caValue := strings.TrimSpace(c.CertificateAuthority); caValue != "" {
		if _, err := os.Stat(caValue); err != nil {
			return fmt.Errorf("certificate_authority must be a valid file path: %w", err)
		}
	}

	return nil
}

func prometheusToolsetParser(ctx context.Context, primitive toml.Primitive, md toml.MetaData) (api.ExtendedConfig, error) {
	var cfg Config
	if err := md.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, err
	}

	// If certificate_authority is provided, resolve it relative to the config directory if it's a relative path
	if cfg.CertificateAuthority != "" {
		configDir := config.ConfigDirPathFromContext(ctx)
		if configDir != "" && !filepath.IsAbs(cfg.CertificateAuthority) {
			cfg.CertificateAuthority = filepath.Join(configDir, cfg.CertificateAuthority)
		}
	}

	return &cfg, nil
}

func init() {
	config.RegisterToolsetConfig("prometheus", prometheusToolsetParser)
}
