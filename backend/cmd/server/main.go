package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nonot/go-stack-tpl/backend/internal/api"
	appconfig "github.com/nonot/go-stack-tpl/backend/internal/config"

	"github.com/nonot/go-stack-tpl/backend/internal/cache"
	"github.com/nonot/go-stack-tpl/backend/internal/database"
	"github.com/nonot/go-stack-tpl/backend/internal/logger"
	"github.com/nonot/go-stack-tpl/backend/internal/metrics"
	auth "github.com/nonot/go-stack-tpl/backend/internal/middleware"
	userapp "github.com/nonot/go-stack-tpl/backend/internal/users/application"
)

func main() {
	cfg, err := appconfig.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.New(cfg.Server.Env)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	// Fast path: write OpenAPI spec without connecting to any external service.
	if cfg.Server.WriteSpecOnly {
		api.WriteSpec(cfg, log)
		log.Info("spec written, exiting")
		return
	}

	db, err := database.NewPostgres(cfg.Database.URL)
	if err != nil {
		log.Fatal("postgres connection failed", logger.Error(err))
	}
	defer db.Close()

	cache, err := cache.NewRedis(cfg.Redis.URL)
	if err != nil {
		log.Fatal("redis connection failed", logger.Error(err))
	}
	defer cache.Close()

	authenticator, err := auth.NewAuthenticator(cfg.OIDC)
	if err != nil {
		log.Fatal("oidc authenticator init failed", logger.Error(err))
	}

	metricsService := metrics.NewService(nil)
	userRepository := database.NewUserRepository(db)
	userService := userapp.NewService(userRepository, cache.UserCache(), metricsService)

	router := api.NewRouter(cfg, db, cache, authenticator, userService, log)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeoutSeconds) * time.Second,
	}

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("server starting", logger.String("port", cfg.Server.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server stopped unexpectedly", logger.Error(err))
		}
	}()

	<-shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", logger.Error(err))
	}
	log.Info("server stopped")
}
