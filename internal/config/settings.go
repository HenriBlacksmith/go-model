package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

const defaultConfigPath = "config.yaml"

type Settings struct {
	Server   ServerSettings   `yaml:"server"`
	API      APISettings      `yaml:"api"`
	Auth     AuthSettings     `yaml:"auth"`
	Database DatabaseSettings `yaml:"database"`
	Audit    AuditSettings    `yaml:"audit"`
}

type ServerSettings struct {
	Address   string `yaml:"address"`
	ReleaseID string `yaml:"release_id"`
}

type APISettings struct {
	BaseURL         string `yaml:"base_url"`
	DefaultPageSize int    `yaml:"default_page_size"`
}

type AuthSettings struct {
	Enabled    bool   `yaml:"enabled"`
	Issuer     string `yaml:"issuer"`
	JWKSURL    string `yaml:"jwks_url"`
	ScopeClaim string `yaml:"scope_claim"`
	Audience   string `yaml:"audience"`
}

type DatabaseSettings struct {
	URL         string `yaml:"url"`
	PoolSize    int    `yaml:"pool_size"`
	PoolRecycle int    `yaml:"pool_recycle"`
}

type AuditSettings struct {
	Enabled      bool     `yaml:"enabled"`
	ExcludePaths []string `yaml:"exclude_paths"`
}

func DefaultSettings() Settings {
	return Settings{
		Server: ServerSettings{
			Address:   ":8080",
			ReleaseID: "0.0.1",
		},
		API: APISettings{
			BaseURL:         "http://localhost:8080",
			DefaultPageSize: 10,
		},
		Auth: AuthSettings{
			Enabled:    true,
			Issuer:     "http://127.0.0.1:4444/",
			JWKSURL:    "http://127.0.0.1:4444/.well-known/jwks.json",
			ScopeClaim: "scp",
		},
		Database: DatabaseSettings{
			URL:         "postgres://localhost:5432/postgres",
			PoolSize:    10,
			PoolRecycle: 3600,
		},
		Audit: AuditSettings{
			Enabled:      true,
			ExcludePaths: []string{},
		},
	}
}

func Load() (Settings, error) {
	path := os.Getenv("CONFIG_FILE_PATH")
	if path == "" {
		path = defaultConfigPath
	}
	settings, err := readSettings(path)
	if err != nil {
		return Settings{}, err
	}

	overrideFromEnvironment(&settings)
	if err := settings.validate(); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func LoadFile(path string) (Settings, error) {
	settings, err := readSettings(path)
	if err != nil {
		return Settings{}, err
	}
	if err := settings.validate(); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func readSettings(path string) (Settings, error) {
	if strings.TrimSpace(path) == "" {
		return Settings{}, errors.New("configuration file path must not be empty")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("read configuration file %q: %w", path, err)
	}

	settings := DefaultSettings()
	decoder := yaml.NewDecoder(bytes.NewReader(contents), yaml.Strict())
	if err := decoder.Decode(&settings); err != nil {
		return Settings{}, fmt.Errorf("decode configuration file %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return Settings{}, fmt.Errorf("decode configuration file %q: multiple YAML documents are not supported", path)
		}

		return Settings{}, fmt.Errorf("decode configuration file %q: %w", path, err)
	}

	return settings, nil
}

func overrideFromEnvironment(settings *Settings) {
	if value := os.Getenv("ADDR"); value != "" {
		settings.Server.Address = value
	}
	if value := os.Getenv("DATABASE_URL"); value != "" {
		settings.Database.URL = value
	}
	if value := os.Getenv("API_BASE_URL"); value != "" {
		settings.API.BaseURL = value
	}
	if value := os.Getenv("RELEASE_ID"); value != "" {
		settings.Server.ReleaseID = value
	}
}

func (s Settings) validate() error {
	if strings.TrimSpace(s.Server.Address) == "" {
		return errors.New("server.address must not be empty")
	}
	if s.API.DefaultPageSize < 1 || s.API.DefaultPageSize > 100 {
		return errors.New("api.default_page_size must be between 1 and 100")
	}
	if err := validateHTTPURL("api.base_url", s.API.BaseURL); err != nil {
		return err
	}
	if err := validateHTTPURL("auth.issuer", s.Auth.Issuer); err != nil {
		return err
	}
	if err := validateHTTPURL("auth.jwks_url", s.Auth.JWKSURL); err != nil {
		return err
	}
	if s.Auth.ScopeClaim != "scp" && s.Auth.ScopeClaim != "scope" {
		return errors.New("auth.scope_claim must be either scp or scope")
	}
	if strings.TrimSpace(s.Database.URL) == "" {
		return errors.New("database.url must not be empty")
	}
	if s.Database.PoolSize < 1 {
		return errors.New("database.pool_size must be positive")
	}
	if s.Database.PoolRecycle < 1 {
		return errors.New("database.pool_recycle must be positive")
	}

	return nil
}

func validateHTTPURL(name, value string) error {
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%s must be an absolute HTTP or HTTPS URL", name)
	}

	return nil
}
