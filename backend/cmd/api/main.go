package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/autopilot-ai/autopilot/internal/api"
	"github.com/autopilot-ai/autopilot/internal/config"
	"github.com/autopilot-ai/autopilot/internal/middleware"
	"github.com/autopilot-ai/autopilot/internal/repository/postgres"
	"github.com/autopilot-ai/autopilot/internal/repository/redis"
	"github.com/autopilot-ai/autopilot/internal/service"
	"github.com/autopilot-ai/autopilot/pkg/crypto"
	"github.com/autopilot-ai/autopilot/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	log.Info().Msg("Starting Enterprise Autopilot API Server...")

	// Initialize Database
	db, err := postgres.New(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()
	log.Info().Msg("Connected to PostgreSQL")

	// Initialize Redis Cache
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to redis")
	}
	defer redisClient.Close()
	cache := redis.NewCache(redisClient)
	log.Info().Msg("Connected to Redis")

	// Initialize KMS
	kms := crypto.NewLocalKMS(cfg.Security.KMSKey)

	// Initialize Services
	services := service.NewServices(db, cache, kms)

	// Initialize Fiber App
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler:          middleware.ErrorHandler(log),
	})

	// Setup Global Middleware
	app.Use(middleware.RequestIDMiddleware())
	app.Use(middleware.RecoveryMiddleware(log))
	app.Use(middleware.LoggingMiddleware(log))
	app.Use(middleware.CORSMiddleware("*")) // In prod, restrict this via config
	app.Use(middleware.SecurityHeadersMiddleware())
	app.Use(middleware.RateLimitMiddleware(100, 1*time.Minute)) // 100 req/min per IP

	// Setup Router
	routerCfg := api.RouterConfig{
		AccessSecret:  cfg.Security.JWTAccessSecret,
		RefreshSecret: cfg.Security.JWTRefreshSecret,
	}
	router := api.NewRouter(app, services, routerCfg)
	router.Setup()

	// Setup Graceful Shutdown
	go func() {
		addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
		log.Info().Str("addr", addr).Msg("Server listening")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Allow 10 seconds for graceful shutdown
	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.Shutdown(); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited properly")
}
