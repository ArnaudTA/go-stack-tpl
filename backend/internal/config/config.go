package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/ia-generative/backend/internal/ctxkeys"
)

type Config struct {
	UiEnabled           bool
	Env                 string
	Port                string
	DatabaseURL         string
	RedisURL            string
	KeycloakURL         string
	KeycloakRealm       string
	KeycloakClientID    string
	KeycloakRedirectURI string
	KeycloakPublicURI   string
	JWKSEndpoint        string

	// CORS
	CORSAllowedOrigins   []string
	CORSAllowedMethods   []string
	CORSAllowedHeaders   []string
	CORSExposedHeaders   []string
	CORSAllowCredentials bool
	CORSMaxAgeSeconds    int

	// Architecture B : Email challenge
	SMTPHost       string
	SMTPPort       string
	SMTPFrom       string
	SMTPAuthType   string // none | plain | login | crammd5
	SMTPUsername   string
	SMTPPassword   string
	SMTPEncryption string // none | starttls | tls
}

func Load() *Config {
	keycloakRealm := getEnv("KEYCLOAK_REALM", "myapp")

	defaultAllowHeaders := []string{
		"Accept",
		string(ctxkeys.HeaderAuthorization),
		"Content-Type",
		"Origin",
		string(ctxkeys.HeaderXApiKey),
		string(ctxkeys.HeaderXForwardedFor), // Source IP du client (dernière IP dans la chaîne)
		"X-Forwarded-Proto",                 // HTTP ou HTTPS
		"X-Forwarded-Method",                // Méthode HTTP originale (utile si un proxy modifie la méthode)
		"X-Forwarded-Host",                  // Host original de la requête
		"X-Forwarded-Uri",                   // URI original de la requête
	}
	return &Config{
		UiEnabled:           parseBool(getEnv("UI_ENABLED", "false"), false),
		Env:                 getEnv("ENV", "development"),
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://myapp:myapp@localhost:5432/myappdb?sslmode=disable"),
		RedisURL:            getEnv("REDIS_URL", "redis://localhost:6379"),
		KeycloakRealm:       keycloakRealm,
		KeycloakClientID:    getEnv("KEYCLOAK_CLIENT_ID", "myapp-cli"),
		KeycloakRedirectURI: getEnv("KEYCLOAK_REDIRECT_URI", "http://localhost:8082/"),
		KeycloakPublicURI:   getEnv("KEYCLOAK_PUBLIC_URI", "http://localhost:8081/"),
		JWKSEndpoint:        getEnv("JWKS_ENDPOINT", "http://keycloak/realms/myapp/protocol/openid-connect/certs"),
		// CORS
		CORSAllowedOrigins:   parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "*")),
		CORSAllowedMethods:   parseCSV(getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS")),
		CORSAllowedHeaders:   parseCSV(getEnv("CORS_ALLOWED_HEADERS", strings.Join(defaultAllowHeaders, ","))),
		CORSExposedHeaders:   parseCSV(getEnv("CORS_EXPOSED_HEADERS", "")),
		CORSAllowCredentials: parseBool(getEnv("CORS_ALLOW_CREDENTIALS", "false"), false),
		CORSMaxAgeSeconds:    parseInt(getEnv("CORS_MAX_AGE_SECONDS", "300"), 300),
		// Architecture B : Email challenge
		SMTPHost:       getEnv("SMTP_HOST", "localhost"),
		SMTPPort:       getEnv("SMTP_PORT", "1025"),
		SMTPFrom:       getEnv("SMTP_FROM", "backend@localhost"),
		SMTPAuthType:   getEnv("SMTP_AUTH_TYPE", "none"),
		SMTPUsername:   getEnv("SMTP_USERNAME", ""),
		SMTPPassword:   getEnv("SMTP_PASSWORD", ""),
		SMTPEncryption: getEnv("SMTP_ENCRYPTION", "none"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}

	raw := strings.Split(value, ",")
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		result = append(result, item)
	}
	return result
}

func parseBool(value string, fallback bool) bool {
	b, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return b
}

func parseInt(value string, fallback int) int {
	i, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return i
}
