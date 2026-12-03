package main

import (
	"log"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api"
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

	server := api.New(cfg, logger)
	defer server.Close()
	logger.Info("starting cladflow api", zap.String("address", cfg.Address()))
	if err := server.Listen(cfg.Address()); err != nil {
		logger.Fatal("failed to start api", zap.Error(err))
	}
}
