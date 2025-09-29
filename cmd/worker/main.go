package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo-api/internal/config"
	"todo-api/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger.Init(cfg.Log.Level)

	logger.InfoLog("Starting worker...")

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker goroutines
	go startEmailWorker(ctx)
	go startCleanupWorker(ctx)
	go startNotificationWorker(ctx)

	logger.InfoLog("Worker started successfully")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.InfoLog("Shutdown signal received, stopping worker...")

	// Cancel context to stop all workers
	cancel()

	// Give workers time to finish
	time.Sleep(5 * time.Second)

	logger.InfoLog("Worker stopped")
}

// startEmailWorker starts the email processing worker
func startEmailWorker(ctx context.Context) {
	logger.InfoLog("Email worker started")
	
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.InfoLog("Email worker stopping...")
			return
		case <-ticker.C:
			// Process email queue
			processEmailQueue()
		}
	}
}

// startCleanupWorker starts the cleanup worker
func startCleanupWorker(ctx context.Context) {
	logger.InfoLog("Cleanup worker started")
	
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.InfoLog("Cleanup worker stopping...")
			return
		case <-ticker.C:
			// Clean up old data
			processCleanup()
		}
	}
}

// startNotificationWorker starts the notification worker
func startNotificationWorker(ctx context.Context) {
	logger.InfoLog("Notification worker started")
	
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.InfoLog("Notification worker stopping...")
			return
		case <-ticker.C:
			// Process notifications
			processNotifications()
		}
	}
}

// processEmailQueue processes pending emails
func processEmailQueue() {
	logger.DebugLog("Processing email queue...")
	// TODO: Implement email processing logic
}

// processCleanup performs cleanup tasks
func processCleanup() {
	logger.DebugLog("Running cleanup tasks...")
	// TODO: Implement cleanup logic
}

// processNotifications processes pending notifications
func processNotifications() {
	logger.DebugLog("Processing notifications...")
	// TODO: Implement notification processing logic
}
