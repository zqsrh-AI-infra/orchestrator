package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"modelflow-orchestrator/internal/api"
	"modelflow-orchestrator/internal/config"
	"modelflow-orchestrator/internal/core"
	"modelflow-orchestrator/internal/inference"
	"modelflow-orchestrator/internal/metrics"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load("config.yaml")
	if err != nil {
		logger.Warn("Failed to load config, using defaults", zap.Error(err))
	}

	registry := core.NewRegistry()
	scheduler := core.NewScheduler(registry, logger)
	client := inference.NewClient(logger)
	healthChecker := core.NewHealthChecker(registry, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go healthChecker.Start(ctx)

	router := api.NewRouter(registry, client, logger, scheduler)
	router.SetupRoutes()

	server := &http.Server{
		Addr:    cfg.Server.Address(),
		Handler: router.Engine(),
	}

	go func() {
		logger.Info("Starting server", zap.String("addr", cfg.Server.Address()))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	if err := client.Close(); err != nil {
		logger.Error("Failed to close client", zap.Error(err))
	}

	metrics.RegistryInstances.Set(0)
	logger.Info("Server exited")
}

func loadConfigOrDefault(configPath string) *config.Config {
	cfg, err := config.Load(configPath)
	if err != nil {
		return &config.Config{
			Server: config.ServerConfig{
				Host: "0.0.0.0",
				Port: 8080,
			},
		}
	}
	return cfg
}

func defaultAddress() string {
	return fmt.Sprintf("0.0.0.0:%d", 8080)
}