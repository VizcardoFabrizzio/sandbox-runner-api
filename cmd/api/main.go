package main

import (
	"fmt"
	"os"

	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/config"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/infrastructure/http/router"
	"github.com/VizcardoFabrizzio/sandbox-runner-api/internal/platform/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)

	r := router.New(log)

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	log.Info("server starting", "addr", addr, "env", cfg.AppEnv)

	if err := r.Run(addr); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
