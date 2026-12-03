package main

import (
	"log"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/worker"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = logger.Sync()
	}()

	process, err := worker.New(cfg, logger)
	if err != nil {
		logger.Fatal("failed to initialize worker", zap.Error(err))
	}
	defer process.Shutdown()

	logger.Info("starting cladflow worker")
	if err := process.Run(); err != nil {
		logger.Fatal("worker stopped", zap.Error(err))
	}
}
