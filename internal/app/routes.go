package app

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"todo-api/pkg/middleware"
)

// SetupRoutes sets up all application routes
func (a *App) SetupRoutes() chi.Router {
	// Get container with all dependencies
	container := a.NewContainer()

	// Setup router
	router := chi.NewRouter()

	// Apply middleware
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.CORS)
	router.Use(middleware.Timeout(60 * time.Second))

	// Health check endpoint
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	})

	// API routes
	router.Route("/api/v1", func(r chi.Router) {
		container.TodoHandler.RegisterRoutes(r)
		container.UserHandler.RegisterRoutes(r)
	})

	return router
}
