package prometheus

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/containers/kubernetes-mcp-server/pkg/config"
	"github.com/stretchr/testify/suite"
)

type ConfigSuite struct {
	suite.Suite
	tempDir string
	caFile  string
}

func (s *ConfigSuite) SetupTest() {
	s.tempDir = s.T().TempDir()
	s.caFile = filepath.Join(s.tempDir, "ca.crt")
	err := os.WriteFile(s.caFile, []byte("test ca content"), 0644)
	s.Require().NoError(err)
}

func (s *ConfigSuite) TestValidation() {
	s.Run("requires url", func() {
		cfg := &Config{}
		err := cfg.Validate()
		s.Error(err)
		s.Contains(err.Error(), "url is required")
	})

	s.Run("validates url format", func() {
		cfg := &Config{URL: "not-a-url"}
		err := cfg.Validate()
		s.Error(err)
		s.Contains(err.Error(), "must be a valid URL")
	})

	s.Run("validates auth_mode", func() {
		cfg := &Config{URL: "https://prometheus:9090", AuthMode: "invalid"}
		err := cfg.Validate()
		s.Error(err)
		s.Contains(err.Error(), "auth_mode must be one of")
	})

	s.Run("defaults auth_mode to kubeconfig", func() {
		cfg := &Config{URL: "https://prometheus:9090"}
		err := cfg.Validate()
		s.NoError(err)
		s.Equal(AuthModeKubeconfig, cfg.AuthMode)
	})

	s.Run("accepts kubeconfig auth_mode", func() {
		cfg := &Config{
			URL:      "https://prometheus:9090",
			AuthMode: AuthModeKubeconfig,
		}
		err := cfg.Validate()
		s.NoError(err)
	})

	s.Run("accepts serviceaccount auth_mode", func() {
		cfg := &Config{
			URL:      "https://prometheus:9090",
			AuthMode: AuthModeServiceAccount,
		}
		err := cfg.Validate()
		s.NoError(err)
	})

	s.Run("accepts none auth_mode", func() {
		cfg := &Config{
			URL:      "http://localhost:9090",
			AuthMode: AuthModeNone,
		}
		err := cfg.Validate()
		s.NoError(err)
	})

	s.Run("accepts insecure https", func() {
		cfg := &Config{
			URL:      "https://prometheus:9090",
			AuthMode: AuthModeKubeconfig,
			Insecure: true,
		}
		err := cfg.Validate()
		s.NoError(err)
	})

	s.Run("validates certificate_authority file exists", func() {
		cfg := &Config{
			URL:                  "https://prometheus:9090",
			AuthMode:             AuthModeKubeconfig,
			CertificateAuthority: "/nonexistent/ca.crt",
		}
		err := cfg.Validate()
		s.Error(err)
		s.Contains(err.Error(), "certificate_authority must be a valid file path")
	})

	s.Run("accepts valid certificate_authority", func() {
		cfg := &Config{
			URL:                  "https://prometheus:9090",
			AuthMode:             AuthModeKubeconfig,
			CertificateAuthority: s.caFile,
		}
		err := cfg.Validate()
		s.NoError(err)
	})
}

func (s *ConfigSuite) TestTOMLParsing() {
	s.Run("parses minimal config", func() {
		tomlContent := `
[toolset_configs.prometheus]
url = "https://prometheus:9090"
`
		cfg, err := config.ReadToml([]byte(tomlContent))
		s.Require().NoError(err)

		promCfg, ok := cfg.GetToolsetConfig("prometheus")
		s.Require().True(ok)

		pc, ok := promCfg.(*Config)
		s.Require().True(ok)
		s.Equal("https://prometheus:9090", pc.URL)
		// AuthMode is set to default "kubeconfig" during validation
		s.Equal(AuthModeKubeconfig, pc.AuthMode)
	})

	s.Run("parses complete config", func() {
		tomlContent := `
[toolset_configs.prometheus]
url = "https://prometheus:9090"
auth_mode = "serviceaccount"
insecure = true
`
		cfg, err := config.ReadToml([]byte(tomlContent))
		s.Require().NoError(err)

		promCfg, ok := cfg.GetToolsetConfig("prometheus")
		s.Require().True(ok)

		pc, ok := promCfg.(*Config)
		s.Require().True(ok)
		s.Equal("https://prometheus:9090", pc.URL)
		s.Equal("serviceaccount", pc.AuthMode)
		s.True(pc.Insecure)
	})

	s.Run("resolves relative certificate_authority path", func() {
		tomlContent := `
[toolset_configs.prometheus]
url = "https://prometheus:9090"
certificate_authority = "ca.crt"
`
		cfg, err := config.ReadToml([]byte(tomlContent), config.WithDirPath(s.tempDir))
		s.Require().NoError(err)

		promCfg, ok := cfg.GetToolsetConfig("prometheus")
		s.Require().True(ok)

		pc, ok := promCfg.(*Config)
		s.Require().True(ok)
		s.Equal(s.caFile, pc.CertificateAuthority)
	})
}

func TestConfig(t *testing.T) {
	suite.Run(t, new(ConfigSuite))
}
