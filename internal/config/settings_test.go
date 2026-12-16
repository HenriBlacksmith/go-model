package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testConfigYAML = `server:
  address: ":8090"
  release_id: "test-release"
api:
  base_url: "https://api.example.test"
  default_page_size: 20
auth:
  issuer: "https://auth.example.test/"
  jwks_url: "https://auth.example.test/jwks.json"
  scope_claim: "scope"
  audience: "model-api"
database:
  url: "postgres://example.test/model"
  pool_size: 4
  pool_recycle: 45
audit:
  enabled: false
  exclude_paths:
    - "/health"
`

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	return path
}

func TestLoadFile(t *testing.T) {
	settings, err := LoadFile(writeConfig(t, testConfigYAML))
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if settings.Server.Address != ":8090" || settings.Server.ReleaseID != "test-release" {
		t.Errorf("server settings = %+v", settings.Server)
	}
	if settings.API.BaseURL != "https://api.example.test" || settings.API.DefaultPageSize != 20 {
		t.Errorf("API settings = %+v", settings.API)
	}
	if settings.Auth.ScopeClaim != "scope" || settings.Auth.Audience != "model-api" {
		t.Errorf("auth settings = %+v", settings.Auth)
	}
	if settings.Database.PoolSize != 4 || settings.Database.PoolRecycle != 45 {
		t.Errorf("database settings = %+v", settings.Database)
	}
	if settings.Audit.Enabled || len(settings.Audit.ExcludePaths) != 1 || settings.Audit.ExcludePaths[0] != "/health" {
		t.Errorf("audit settings = %+v", settings.Audit)
	}
}

func TestRepositoryConfigFileLoads(t *testing.T) {
	path := filepath.Join("..", "..", defaultConfigPath)
	if _, err := LoadFile(path); err != nil {
		t.Fatalf("LoadFile(%q) error = %v", path, err)
	}
}

func TestLoadFileUsesDefaultsForOmittedSettings(t *testing.T) {
	settings, err := LoadFile(writeConfig(t, `api:
  base_url: "http://api.example.test"
database:
  url: "postgres://example.test/model"
`))
	if err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if settings.API.DefaultPageSize != 10 ||
		settings.Database.PoolSize != 10 ||
		settings.Database.PoolRecycle != 3600 ||
		!settings.Audit.Enabled {
		t.Fatalf("defaults not applied: %+v", settings)
	}
}

func TestLoadUsesConfigPathAndEnvironmentOverrides(t *testing.T) {
	t.Setenv("CONFIG_FILE_PATH", writeConfig(t, testConfigYAML))
	t.Setenv("ADDR", ":9090")
	t.Setenv("DATABASE_URL", "postgres://override.example.test/model")
	t.Setenv("API_BASE_URL", "http://override.example.test")
	t.Setenv("RELEASE_ID", "override-release")

	settings, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if settings.Server.Address != ":9090" ||
		settings.Database.URL != "postgres://override.example.test/model" ||
		settings.API.BaseURL != "http://override.example.test" ||
		settings.Server.ReleaseID != "override-release" {
		t.Fatalf("environment overrides not applied: %+v", settings)
	}
}

func TestLoadFileRejectsUnknownFields(t *testing.T) {
	_, err := LoadFile(writeConfig(t, testConfigYAML+"unknown: true\n"))
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("LoadFile() error = %v, want unknown-field error", err)
	}
}

func TestLoadFileRejectsInvalidSettings(t *testing.T) {
	invalid := strings.Replace(testConfigYAML, "default_page_size: 20", "default_page_size: 0", 1)
	if _, err := LoadFile(writeConfig(t, invalid)); err == nil {
		t.Fatal("LoadFile() succeeded with an invalid default page size")
	}
}

func TestLoadFileRejectsMultipleDocuments(t *testing.T) {
	_, err := LoadFile(writeConfig(t, testConfigYAML+"---\napi: {}\n"))
	if err == nil || !strings.Contains(err.Error(), "multiple YAML documents") {
		t.Fatalf("LoadFile() error = %v, want multiple-document error", err)
	}
}
