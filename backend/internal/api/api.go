package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/metrics"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	"github.com/nonot/go-stack-tpl/backend/internal/cache"
	appconfig "github.com/nonot/go-stack-tpl/backend/internal/config"

	auth "github.com/nonot/go-stack-tpl/backend/internal/middleware"
	usersapp "github.com/nonot/go-stack-tpl/backend/internal/users/application"
	"github.com/nonot/go-stack-tpl/backend/internal/users/domain"
	"github.com/nonot/go-stack-tpl/backend/internal/users/ports"
)

const MetricPath = "/metrics"
const ReadyPath = "/readyz"
const HealthPath = "/healthz"

var SpecialPaths = []string{MetricPath, ReadyPath, HealthPath}

// newHumaConfig returns the shared huma configuration for the API.
func newHumaConfig(cfg *appconfig.Config) huma.Config {
	config := huma.DefaultConfig("Go Stack Template API", "0.1.0")
	config.OpenAPIPath = "/openapi"
	config.DocsRenderer = huma.DocsRendererSwaggerUI
	config.CreateHooks = nil
	config.OpenAPI.Servers = []*huma.Server{{URL: cfg.Server.PublicURL + "/api"}}
	config.OpenAPI.Security = []map[string][]string{{"Authorization": {"basic"}}}
	config.OpenAPI.Components = &huma.Components{SecuritySchemes: map[string]*huma.SecurityScheme{
		"Authorization": {
			Type:         "http",
			Name:         "Authorization Code",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
		"OIDC": {
			Type: "oauth2",
			Flows: &huma.OAuthFlows{
				AuthorizationCode: &huma.OAuthFlow{
					Extensions: map[string]interface{}{
						"client_id": "stack-swagger",
					},
					AuthorizationURL: "http://localhost:8081/realms/stack/protocol/openid-connect/auth",
					TokenURL:         "http://localhost:8081/realms/stack/protocol/openid-connect/token",
					Scopes: map[string]string{
						"basic": "openid",
					},
				},
			},
			Name: "OIDC",
		},
	}}
	return config
}

// WriteSpec writes docs/openapi.json from the route definitions.
// It does not connect to any external service.
func WriteSpec(cfg *appconfig.Config, log *zap.Logger) {
	router := chi.NewRouter()
	api := humachi.New(router, newHumaConfig(cfg))
	registerAuthRoutes(api, cfg)
	registerUserRoutes(api, nil)

	if err := os.MkdirAll("docs", 0o750); err != nil {
		log.Panic("failed to create docs directory", zap.Error(err))
	}

	f, err := os.Create("docs/openapi.json")
	if err != nil {
		log.Panic("failed to create spec file", zap.Error(err))
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "\t")
	if err := enc.Encode(api.OpenAPI()); err != nil {
		log.Panic("failed to encode spec", zap.Error(err))
	}
}

func NewRouter(cfg *appconfig.Config, db *sqlx.DB, cache *cache.Redis, authenticator *auth.Authenticator, userService *usersapp.Service, logger *zap.Logger) http.Handler {
	router := chi.NewRouter()

	// Collect metrics for incoming HTTP requests automatically.
	router.Use(metrics.Collector(metrics.CollectorOpts{
		Host:  true,
		Proto: true,
		Skip: func(r *http.Request) bool {
			return slices.Contains(SpecialPaths, r.URL.Path)
		},
	}))

	router.Use(chimiddleware.RequestID)
	router.Use(chimiddleware.RealIP)
	router.Use(chimiddleware.Recoverer)

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.CORS.AllowedOrigins,
		AllowedMethods:   cfg.Server.CORS.AllowedMethods,
		AllowedHeaders:   cfg.Server.CORS.AllowedHeaders,
		AllowCredentials: cfg.Server.CORS.AllowCredentials,
		MaxAge:           cfg.Server.CORS.MaxAgeSeconds,
	}))
	router.Use(authenticator.Middleware)
	router.Handle(MetricPath, metrics.Handler())

	router.Get(HealthPath, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get(ReadyPath, func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "postgres unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := cache.Ping(ctx); err != nil {
			http.Error(w, "redis unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	router.Route("/api", func(apiRouter chi.Router) {
		api := humachi.New(apiRouter, newHumaConfig(cfg))
		registerAuthRoutes(api, cfg)
		registerUserRoutes(api, userService)
	})

	// Collect metrics for outgoing HTTP requests automatically.
	transport := metrics.Transport(metrics.TransportOpts{
		Host: true,
	})
	http.DefaultClient.Transport = transport(http.DefaultTransport)

	if cfg.Frontend.Enabled {
		logger.Info("frontend enabled, mounting static file server")
		frontendPath := "/static"
		idx, err := prepareIdxHtml(frontendPath, logger)
		if err == nil {
			router.Handle("/*", spaHandler(frontendPath, idx))
		}
	}

	return router
}

type authConfigOutput struct {
	Body struct {
		IssuerURL        string `json:"issuer_url"`
		AuthorizationURL string `json:"authorization_url"`
		TokenURL         string `json:"token_url"`
		LogoutURL        string `json:"logout_url"`
		ClientID         string `json:"client_id"`
	}
}

type meOutput struct {
	Body *auth.Principal
}

func registerAuthRoutes(api huma.API, cfg *appconfig.Config) {
	huma.Register(api, huma.Operation{
		OperationID: "auth-config",
		Method:      http.MethodGet,
		Path:        "/auth/config",
		Tags:        []string{"auth"},
		Summary:     "OIDC client settings",
	}, func(ctx context.Context, _ *struct{}) (*authConfigOutput, error) {
		issuer := strings.TrimRight(cfg.OIDC.IssuerURL, "/")
		output := &authConfigOutput{}
		output.Body.IssuerURL = issuer
		output.Body.AuthorizationURL = issuer + "/protocol/openid-connect/auth"
		output.Body.TokenURL = issuer + "/protocol/openid-connect/token"
		output.Body.LogoutURL = issuer + "/protocol/openid-connect/logout"
		output.Body.ClientID = cfg.OIDC.ClientID
		return output, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "me",
		Method:      http.MethodGet,
		Path:        "/me",
		Tags:        []string{"auth"},
		Summary:     "Current caller profile",
		Security:    []map[string][]string{{"bearerAuth": {}}},
	}, func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		principal, ok := auth.PrincipalFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("missing access token")
		}
		return &meOutput{Body: principal}, nil
	})
}

type listUsersOutput struct {
	Body struct {
		Users []domain.User `json:"users"`
	}
}

type getUserInput struct {
	ID string `path:"id" format:"uuid"`
}

type getUserOutput struct {
	Body *domain.User
}

type createUserInput struct {
	Body struct {
		Email       string `json:"email" format:"email" maxLength:"255"`
		DisplayName string `json:"display_name" maxLength:"255"`
	}
}

type createUserOutput struct {
	Body *domain.User
}

func registerUserRoutes(api huma.API, service *usersapp.Service) {
	security := []map[string][]string{{"bearerAuth": {}}}

	huma.Register(api, huma.Operation{
		OperationID: "list-demo-users",
		Method:      http.MethodGet,
		Path:        "/users",
		Tags:        []string{"users"},
		Summary:     "List demo users",
		Description: "Returns example records stored in PostgreSQL.",
		Security:    security,
	}, func(ctx context.Context, _ *struct{}) (*listUsersOutput, error) {
		if _, ok := auth.PrincipalFromContext(ctx); !ok {
			return nil, huma.Error401Unauthorized("missing access token")
		}
		items, err := service.List(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to list users")
		}
		output := &listUsersOutput{}
		output.Body.Users = items
		return output, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-demo-user",
		Method:      http.MethodGet,
		Path:        "/users/{id}",
		Tags:        []string{"users"},
		Summary:     "Get a demo user",
		Description: "Fetches from Redis first and falls back to PostgreSQL on cache miss.",
		Security:    security,
	}, func(ctx context.Context, input *getUserInput) (*getUserOutput, error) {
		if _, ok := auth.PrincipalFromContext(ctx); !ok {
			return nil, huma.Error401Unauthorized("missing access token")
		}
		item, err := service.Get(ctx, input.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, huma.Error404NotFound("user not found")
			}
			return nil, huma.Error500InternalServerError("failed to load user")
		}
		return &getUserOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-demo-user",
		Method:        http.MethodPost,
		Path:          "/users",
		Tags:          []string{"users"},
		Summary:       "Create a demo user",
		Description:   "Inserts into PostgreSQL and stores the created record in Redis.",
		Security:      security,
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *createUserInput) (*createUserOutput, error) {
		if _, ok := auth.PrincipalFromContext(ctx); !ok {
			return nil, huma.Error401Unauthorized("missing access token")
		}
		item, err := service.Create(ctx, ports.CreateUserInput{
			Email:       input.Body.Email,
			DisplayName: input.Body.DisplayName,
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to create user")
		}
		return &createUserOutput{Body: item}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "delete-demo-user",
		Method:        http.MethodDelete,
		Path:          "/users/{id}",
		Tags:          []string{"users"},
		Summary:       "Delete a demo user",
		Description:   "Deletes a user from PostgreSQL and removes the record from Redis.",
		Security:      security,
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, input *getUserInput) (*struct{}, error) {
		if _, ok := auth.PrincipalFromContext(ctx); !ok {
			return nil, huma.Error401Unauthorized("missing access token")
		}
		err := service.Delete(ctx, input.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, huma.Error404NotFound("user not found")
			}
			return nil, huma.Error500InternalServerError("failed to delete user")
		}

		return &struct{}{}, nil
	})
}

// prepareIdxHtml copies the frontend files from srcDir into dstDir, writes
// an /env.js file with runtime variables, and injects a script tag into
// index.html so the SPA loads the runtime config. It creates dstDir if needed.
func prepareIdxHtml(srcDir string, logger *zap.Logger) (string, error) {
	idxPath := filepath.Join(srcDir, "index.html")

	// Inject script tag into index.html in dstDir
	data, err := os.ReadFile(idxPath)
	if err != nil {
		logger.Fatal("index.html not found in frontend dist", zap.String("path", idxPath))
		return "", errors.New("Unable to find index.html")
	}
	content := string(data)

	return content, nil
}

// spaHandler returns an http.Handler that serves files from dir and falls back
// to index.html for not-found paths (SPA behavior).
func spaHandler(dir string, idxHtml string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prefer to serve files that exist; otherwise serve index.html
		p := filepath.Join(dir, path.Clean(r.URL.Path))
		// If path is directory or root, serve index
		fi, err := os.Stat(p)
		if err == nil && !fi.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		// Serve index.html modified
		w.Write([]byte(idxHtml))
	})
}
