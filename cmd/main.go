package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/harshit.sidhwa/SettleX/internal/boot"
	"github.com/harshit.sidhwa/SettleX/internal/config"
	"github.com/harshit.sidhwa/SettleX/internal/database"
	"github.com/harshit.sidhwa/SettleX/pkg/logger"
)

func main() {
	// Load configuration
	var cfg config.Config
	configPath := config.GetConfigPath()
	if _, err := toml.DecodeFile(configPath, &cfg); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	appLogger := logger.New()
	appLogger.Info("Starting SettleX API server", "config", configPath)

	// Connect to database
	db, err := database.Connect(cfg.Database)
	if err != nil {
		appLogger.Error("Failed to connect to database", "error", err)
	}
	defer db.Close()

	// Initialize application container
	router := boot.NewContainer(db, appLogger)

	// Setup HTTP router
	muxRouter := router.SetupRoutes()

	// Configure HTTP server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      muxRouter,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Server starting", "address", serverAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			appLogger.Error("Server error", "error", err)
		}
	}()

	appLogger.Info("Server started successfully", "port", cfg.Server.Port)

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Error("Server forced to shutdown", "error", err)
	}

	appLogger.Info("Server stopped gracefully")
}
