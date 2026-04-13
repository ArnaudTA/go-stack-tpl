package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	humachi "github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/metrics"
	"go.uber.org/zap"

	"github.com/ia-generative/backend/internal/cache"
	"github.com/ia-generative/backend/internal/config"
	"github.com/ia-generative/backend/internal/db"
	"github.com/ia-generative/backend/internal/handler"
	authmw "github.com/ia-generative/backend/internal/middleware"
	"github.com/ia-generative/backend/internal/repository"
	"github.com/ia-generative/backend/internal/service"
)

func main() {
	cfg := config.Load()

	// Logger
	logger, err := buildLogger(cfg.Env)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// Postgres
	pg, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("failed to connect to postgres", zap.Error(err))
	}
	defer pg.Close()

	// Redis
	rdb, err := cache.NewRedis(cfg.RedisURL)
	if err != nil {
		logger.Fatal("failed to connect to redis", zap.Error(err))
	}
	defer rdb.Close()

	// Layers
	dummyRepo := repository.NewDummyRepository(pg)
	emailSvc := service.NewEmailService(
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom,
		service.SMTPAuthType(cfg.SMTPAuthType),
		cfg.SMTPUsername, cfg.SMTPPassword,
		service.SMTPEncryption(cfg.SMTPEncryption),
	)
	dummySvc := service.NewDummyServiceWithConfig(dummyRepo, rdb, emailSvc, logger, cfg)

	probeHandler := handler.NewProbeHandler(pg, rdb, logger)
	discoverHandler := handler.NewDiscoverHandler(cfg, dummySvc)
	dummyHandler := handler.NewDummyHandler(dummySvc, cfg, logger)

	// Base router with global middleware
	r := chi.NewRouter()
	r.Use(authmw.HeaderExtract(logger))

	// Collect metrics for incoming HTTP requests automatically.
	r.Use(metrics.Collector(metrics.CollectorOpts{
		Host:  false,
		Proto: true,
		Skip: func(r *http.Request) bool {
			return r.Method == "OPTIONS"
		},
	}))

	r.Use(authmw.CORS(authmw.CORSOptions{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   cfg.CORSAllowedMethods,
		AllowedHeaders:   cfg.CORSAllowedHeaders,
		ExposedHeaders:   cfg.CORSExposedHeaders,
		AllowCredentials: cfg.CORSAllowCredentials,
		MaxAgeSeconds:    cfg.CORSMaxAgeSeconds,
	}))
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	// Kubernetes probes & metrics — not documented in Swagger
	r.Get("/healthz", probeHandler.Liveness)
	r.Get("/readyz", probeHandler.Readiness)
	r.Handle("/metrics", metrics.Handler())

	// API sub-router: JWT middleware runs in optional mode (sets user in ctx when
	// a valid token is present but never rejects the request by itself — each
	// protected handler enforces authentication independently).
	apiRouter := chi.NewRouter()
	// apiRouter.Use(authmw.JWTAuth(cfg.JWKSEndpoint, logger, false))
	r.Mount("/api", apiRouter)

	// Huma — strongly-typed API with automatic OpenAPI/Swagger generation.
	// Swagger UI:   /api/docs
	// OpenAPI spec: /api/openapi.json and /api/openapi.yaml
	humaConfig := huma.DefaultConfig("My App API", "1.0.0")
	humaConfig.Info.Description = "REST API template — Keycloak JWT authentication, Postgres, Redis."
	humaConfig.Servers = []*huma.Server{{URL: "/api", Description: "API server"}}
	humaConfig.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"BearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
	}
	api := humachi.New(apiRouter, humaConfig)

	discoverHandler.Register(api)
	dummyHandler.Register(api)

	// If the frontend was embedded into the pod/image, prepare a cached
	// copy at startup. This allows us to generate an /env.js with runtime config and inject a script tag into index.html
	// without modifying the original files on disk.
	// The SPA can then read config from window.__ENV at runtime.
	// This approach avoids per-request modifications and allows the frontend to be built separately from the backend.
	// If the frontend is not present, we simply skip this step and don't serve any static files.
	if cfg.UiEnabled {
		frontendPath := "/static"
		idx, err := prepareIdxHtml(frontendPath, logger)
		if err == nil {
			r.Handle("/*", spaHandler(frontendPath, idx))
		}
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("dummy service starting", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("forced shutdown", zap.Error(err))
	}

	logger.Info("server stopped")
}

func buildLogger(env string) (*zap.Logger, error) {
	if env == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}

// prepareIdxHtml copies the frontend files from srcDir into dstDir, writes
// an /env.js file with runtime variables, and injects a script tag into
// index.html so the SPA loads the runtime config. It creates dstDir if needed.
func prepareIdxHtml(srcDir string, logger *zap.Logger) (string, error) {
	idxPath := filepath.Join(srcDir, "index.html")

	// Generate env.js in dstDir
	apiURL := os.Getenv("VITE_API_URL")
	if apiURL == "" {
		apiURL = "/api"
	}
	exampleURL := os.Getenv("VITE_EXAMPLE_API_URL")
	envJS := "window.__ENV = {"
	envJS += "  VITE_API_URL: '" + apiURL + "',"
	envJS += "  VITE_EXAMPLE_API_URL: '" + exampleURL + "'"
	envJS += "};"

	// Inject script tag into index.html in dstDir
	data, err := os.ReadFile(idxPath)
	if err != nil {
		logger.Fatal("index.html not found in frontend dist", zap.String("path", idxPath))
		return "", errors.New("Unable to find index.html")
	}
	content := string(data)
	script := "<script>" + envJS + "</script>"
	lower := strings.ToLower(content)
	pos := strings.Index(lower, "</head>")
	if pos != -1 {
		// Insert before closing head
		content = content[:pos] + script + content[pos:]
	} else {
		// Prepend if no head tag
		content = script + content
	}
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
