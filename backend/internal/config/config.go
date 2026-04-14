package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	OIDC     OIDCConfig     `yaml:"oidc"`
	Frontend FrontendConfig `yaml:"frontend"`
}

type ServerConfig struct {
	Env                 string     `yaml:"env"`
	Port                string     `yaml:"port"`
	PublicURL           string     `yaml:"public_url"`
	ReadTimeoutSeconds  int        `yaml:"read_timeout_seconds"`
	WriteTimeoutSeconds int        `yaml:"write_timeout_seconds"`
	IdleTimeoutSeconds  int        `yaml:"idle_timeout_seconds"`
	CORS                CORSConfig `yaml:"cors"`
	WriteSpecOnly       bool       `yaml:"write_spec_only"`
}

type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins"`
	AllowedMethods   []string `yaml:"allowed_methods"`
	AllowedHeaders   []string `yaml:"allowed_headers"`
	AllowCredentials bool     `yaml:"allow_credentials"`
	MaxAgeSeconds    int      `yaml:"max_age_seconds"`
}

type DatabaseConfig struct {
	URL string `yaml:"url"`
}

type RedisConfig struct {
	URL string `yaml:"url"`
}

type OIDCConfig struct {
	IssuerURL       string `yaml:"issuer_url"`
	JWKSURL         string `yaml:"jwks_url"`
	ClientID        string `yaml:"client_id"`
	SwaggerClientID string `yaml:"swagger_client_id"`
}

type FrontendConfig struct {
	Enabled bool `yaml:"enabled"`
}

func Load() (*Config, error) {
	path := getenv("CONFIG_FILE", "config/config.yaml")
	config := defaultConfig()

	if data, err := os.ReadFile(path); err == nil {
		if err := yaml.Unmarshal(data, config); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	applyEnvOverrides(config)
	return config, nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Env:                 "development",
			Port:                "8080",
			PublicURL:           "http://localhost:8080",
			ReadTimeoutSeconds:  10,
			WriteTimeoutSeconds: 15,
			IdleTimeoutSeconds:  30,
			CORS: CORSConfig{
				AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:8080"},
				AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
				AllowedHeaders:   []string{"Authorization", "Content-Type", "Accept"},
				AllowCredentials: true,
				MaxAgeSeconds:    300,
			},
			WriteSpecOnly: false,
		},
		Database: DatabaseConfig{URL: "postgres://stack:stack@localhost:5432/stackdb?sslmode=disable"},
		Redis:    RedisConfig{URL: "redis://localhost:6379/0"},
		OIDC: OIDCConfig{
			IssuerURL:       "http://localhost:8081/realms/stack",
			JWKSURL:         "http://localhost:8081/realms/stack/protocol/openid-connect/certs",
			ClientID:        "stack-web",
			SwaggerClientID: "stack-swagger",
		},
		Frontend: FrontendConfig{Enabled: true},
	}
}

func applyEnvOverrides(config *Config) {
	config.Server.Env = getenv("ENV", config.Server.Env)
	config.Server.Port = getenv("PORT", config.Server.Port)
	config.Server.PublicURL = getenv("PUBLIC_URL", config.Server.PublicURL)
	config.Database.URL = getenv("DATABASE_URL", config.Database.URL)
	config.Redis.URL = getenv("REDIS_URL", config.Redis.URL)
	config.OIDC.IssuerURL = getenv("OIDC_ISSUER_URL", config.OIDC.IssuerURL)
	config.OIDC.JWKSURL = getenv("OIDC_JWKS_URL", config.OIDC.JWKSURL)
	config.OIDC.ClientID = getenv("OIDC_CLIENT_ID", config.OIDC.ClientID)
	config.OIDC.SwaggerClientID = getenv("OIDC_SWAGGER_CLIENT_ID", config.OIDC.SwaggerClientID)
	config.Server.CORS.AllowedOrigins = getCSV("CORS_ALLOWED_ORIGINS", config.Server.CORS.AllowedOrigins)
	config.Server.CORS.AllowedMethods = getCSV("CORS_ALLOWED_METHODS", config.Server.CORS.AllowedMethods)
	config.Server.CORS.AllowedHeaders = getCSV("CORS_ALLOWED_HEADERS", config.Server.CORS.AllowedHeaders)
	config.Server.CORS.AllowCredentials = getBool("CORS_ALLOW_CREDENTIALS", config.Server.CORS.AllowCredentials)
	config.Server.CORS.MaxAgeSeconds = getInt("CORS_MAX_AGE_SECONDS", config.Server.CORS.MaxAgeSeconds)
	config.Frontend.Enabled = getBool("FRONTEND_ENABLED", config.Frontend.Enabled)
	config.Server.WriteSpecOnly = getBool("WRITE_SPEC_ONLY", config.Server.WriteSpecOnly)
}

func getenv(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getCSV(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return fallback
	}
	return values
}

func getBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
