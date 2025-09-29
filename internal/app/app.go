package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"todo-api/internal/config"
	"todo-api/pkg/db"	
	"todo-api/pkg/logger"
)

// App represents the application
type App struct {
	config *config.Config
	db     *db.PostgresDB
	sqlxDB *sqlx.DB
	server *http.Server
}

// NewApp creates a new application instance
func NewApp(cfg *config.Config) (*App, error) {
	// Initialize database
	postgresDB, err := db.NewPostgresDB(cfg.Database.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create sqlx wrapper
	sqlxDB := sqlx.NewDb(postgresDB.DB, "postgres")

	// Initialize logger
	logger.Init(cfg.Log.Level)

	app := &App{
		config: cfg,
		db:     postgresDB,
		sqlxDB: sqlxDB,
	}

	return app, nil
}

// RunMigrations runs database migrations
func (a *App) RunMigrations() error {
	return a.db.RunMigrations("database/migrations")
}


// Start starts the application
func (a *App) Start() error {
	// Setup routes
	router := a.SetupRoutes()

	// Create HTTP server
	a.server = &http.Server{
		Addr:         fmt.Sprintf("%s:%s", a.config.Server.Host, a.config.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting server on %s", a.server.Addr)

	// Start server in a goroutine
	go func() {
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	return nil
}

// Stop gracefully stops the application
func (a *App) Stop(ctx context.Context) error {
	log.Println("Shutting down server...")

	// Shutdown HTTP server
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown HTTP server: %w", err)
	}

	// Close database connection
	if err := a.db.Close(); err != nil {
		return fmt.Errorf("failed to close database: %w", err)
	}

	log.Println("Server stopped gracefully")
	return nil
}

// Run starts the application and handles graceful shutdown
func (a *App) Run() error {
	// Start the application
	if err := a.Start(); err != nil {
		return err
	}

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received")

	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := a.Stop(ctx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	return nil
}
