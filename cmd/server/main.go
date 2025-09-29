package main

import (
	"log"

	"todo-api/internal/app"
	"todo-api/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create app
	application, err := app.NewApp(cfg)
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}

	// Run migrations
	if err := application.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Run app
	if err := application.Run(); err != nil {
		log.Fatalf("App error: %v", err)
	}
}
