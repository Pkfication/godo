package app

import (
	"todo-api/internal/todo"
	"todo-api/internal/user"
)

// Container holds all application dependencies
type Container struct {
	// Repositories
	TodoRepo todo.Repository

	// Services
	TodoService todo.Service
	UserService user.Service

	// Handlers
	TodoHandler *todo.Handler
	UserHandler *user.Handler
}

// NewContainer creates a new dependency container
func (a *App) NewContainer() *Container {
	// Initialize repositories
	todoRepo := todo.NewRepository(a.sqlxDB)

	// Initialize services
	todoService := todo.NewService(todoRepo)
	userService := user.NewService()

	// Initialize handlers
	todoHandler := todo.NewHandler(todoService)
	userHandler := user.NewHandler(userService)

	return &Container{
		TodoRepo:    todoRepo,
		TodoService: todoService,
		UserService: userService,
		TodoHandler: todoHandler,
		UserHandler: userHandler,
	}
}
