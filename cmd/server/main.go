package main

import (
	"log"

	"todo-api/internal/config"
	"todo-api/internal/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create server
	srv, err := server.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Run server
	if err := srv.Run(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
