package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"

	_ "github.com/VizcardoFabrizzio/sandbox-runner-api/docs"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/port"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/application/usecase"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/config"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/router"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/persistence/mysql"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/runner/docker"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/runner/local"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/logger"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/metrics"
)

// @title SandboxRunner API
// @version 1.1.0
// @description API to run code snippets with resource limits. Every response includes an X-Request-ID header.
// @BasePath /
// @accept json
// @produce json
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	db, err := mysql.Open(cfg.DB)
	if err != nil {
		log.Error("failed to connect to MySQL", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Error("failed to close MySQL", "error", err)
		}
	}()

	var runner port.Runner
	if cfg.Runner == "docker" {
		runner = docker.NewRunner(cfg.Limits.MaxOutputBytes)
	} else {
		runner = local.NewRunner(cfg.Limits.MaxOutputBytes)
	}

	repo := mysql.NewExecutionRepository(db)
	metricsRecorder := metrics.New(cfg.Runner)
	executeSnippet := usecase.NewExecuteSnippet(runner, repo, cfg.Limits, log, metricsRecorder)
	getExecution := usecase.NewGetExecution(repo)

	r := router.New(router.Dependencies{
		Log:                log,
		DB:                 db,
		Executor:           executeSnippet,
		History:            getExecution,
		MaxBodyBytes:       cfg.MaxBodyBytes,
		DefaultTimeoutMS:   cfg.Limits.DefaultTimeoutMS,
		APIKey:             cfg.APIKey,
		RateLimitPerMinute: cfg.RateLimitPerMinute,
		MaxConcurrency:     cfg.MaxConcurrency,
		Metrics:            metricsRecorder,
	})

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	log.Info("server starting", "addr", addr, "env", cfg.AppEnv, "runner", cfg.Runner)

	srv := newServer(addr, r)
	if err := srv.ListenAndServe(); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
