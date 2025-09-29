package todo

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service defines the interface for todo business logic
type Service interface {
	CreateTodo(ctx context.Context, req *CreateTodoRequest) (*Todo, error)
	GetTodo(ctx context.Context, id uuid.UUID) (*Todo, error)
	GetTodos(ctx context.Context) ([]*Todo, error)
	UpdateTodo(ctx context.Context, id uuid.UUID, req *UpdateTodoRequest) (*Todo, error)
	DeleteTodo(ctx context.Context, id uuid.UUID) error
}

// todoService implements Service interface
type todoService struct {
	repo Repository
}

// NewService creates a new todo service
func NewService(repo Repository) Service {
	return &todoService{repo: repo}
}

// CreateTodo creates a new todo
func (s *todoService) CreateTodo(ctx context.Context, req *CreateTodoRequest) (*Todo, error) {
	// Validate request
	if req.Title == "" {
		return nil, fmt.Errorf("title is required")
	}
	
	if len(req.Title) > 255 {
		return nil, fmt.Errorf("title must be less than 255 characters")
	}
	
	if len(req.Description) > 1000 {
		return nil, fmt.Errorf("description must be less than 1000 characters")
	}

	now := time.Now()
	todo := &Todo{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		IsDone:      false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	return todo, nil
}

// GetTodo retrieves a todo by ID
func (s *todoService) GetTodo(ctx context.Context, id uuid.UUID) (*Todo, error) {
	todo, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	return todo, nil
}

// GetTodos retrieves all todos
func (s *todoService) GetTodos(ctx context.Context) ([]*Todo, error) {
	todos, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}

	return todos, nil
}

// UpdateTodo updates an existing todo
func (s *todoService) UpdateTodo(ctx context.Context, id uuid.UUID, req *UpdateTodoRequest) (*Todo, error) {
	// Get existing todo
	todo, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}

	// Update fields if provided
	if req.Title != nil {
		if *req.Title == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}
		if len(*req.Title) > 255 {
			return nil, fmt.Errorf("title must be less than 255 characters")
		}
		todo.Title = *req.Title
	}

	if req.Description != nil {
		if len(*req.Description) > 1000 {
			return nil, fmt.Errorf("description must be less than 1000 characters")
		}
		todo.Description = *req.Description
	}

	if req.IsDone != nil {
		todo.IsDone = *req.IsDone
	}

	todo.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}

	return todo, nil
}

// DeleteTodo deletes a todo
func (s *todoService) DeleteTodo(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	return nil
}
