package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"budget-api/api/config"
	"budget-api/api/routes"
	"budget-api/api/shared"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	shared.InitLogger(os.Getenv("LOG_LEVEL"))
	logger := shared.Logger
	slog.SetDefault(logger)

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := shared.InitializeDatabase(cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create Gin router
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Add middleware
	router.Use(shared.LoggingMiddleware())
	router.Use(shared.RecoveryMiddleware())
	router.Use(shared.CORSMiddleware())
	router.Use(shared.TimeoutMiddleware(30 * time.Second))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
		})
	})

	// Register routes
	routes.RegisterRoutes(router, db, cfg)

	// Start server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			slog.Error("Server shutdown error", "error", err)
		}
	}()

	// Listen and serve
	slog.Info("Server starting", "port", cfg.Port, "env", cfg.Env)

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		slog.Error("Failed to create listener", "error", err)
		os.Exit(1)
	}

	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		slog.Error("Server error", "error", err)
		os.Exit(1)
	}

	slog.Info("Server stopped")
}
