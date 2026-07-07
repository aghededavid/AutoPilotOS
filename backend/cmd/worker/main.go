package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/autopilot-ai/autopilot/internal/agent"
	"github.com/autopilot-ai/autopilot/internal/config"
	"github.com/autopilot-ai/autopilot/internal/repository/postgres"
	"github.com/autopilot-ai/autopilot/internal/repository/redis"
	"github.com/autopilot-ai/autopilot/internal/service"
	"github.com/autopilot-ai/autopilot/internal/workflow/temporal"
	"github.com/autopilot-ai/autopilot/pkg/crypto"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Database
	db, err := postgres.New(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis Cache
	redisClient, err := redis.New(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}
	defer redisClient.Close()
	cache := redis.NewCache(redisClient)

	// Initialize KMS
	kms := crypto.NewLocalKMS(cfg.Security.KMSKey)

	// Initialize Services
	services := service.NewServices(db, cache, kms)

	// Initialize Agent Engine
	llmProvider := agent.NewMockProvider() // Use a real provider in prod
	engine := agent.NewEngine(llmProvider)
	toolFactory := agent.NewDefaultToolExecutorFactory()
	orchestrator := agent.NewOrchestrator(engine, toolFactory)

	// Initialize Temporal Client
	temporalClient, err := client.Dial(client.Options{
		HostPort:  cfg.Temporal.HostPort,
		Namespace: cfg.Temporal.Namespace,
	})
	if err != nil {
		// Mock execution if Temporal is not running
		log.Printf("Failed to connect to Temporal: %v. Running in mock worker mode.", err)
		runMockWorker()
		return
	}
	defer temporalClient.Close()

	log.Println("Connected to Temporal server")

	// Create Worker
	w := worker.New(temporalClient, cfg.Temporal.TaskQueue, worker.Options{})

	// Register Workflows and Activities
	activities := temporal.NewActivities(services, orchestrator)
	
	w.RegisterWorkflow(temporal.AgenticWorkflow)
	w.RegisterActivity(activities)

	// Start Worker
	err = w.Start()
	if err != nil {
		log.Fatalf("Failed to start worker: %v", err)
	}

	log.Printf("Temporal worker started on Task Queue: %s", cfg.Temporal.TaskQueue)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down worker...")
	w.Stop()
	log.Println("Worker exited properly")
}

func runMockWorker() {
	// Simple mock worker that just waits for an interrupt
	log.Println("Mock worker running. Press Ctrl+C to exit.")
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Mock worker exited")
}
