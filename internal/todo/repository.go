package todo

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// Repository defines the interface for todo data operations
type Repository interface {
	Create(ctx context.Context, todo *Todo) error
	GetByID(ctx context.Context, id uuid.UUID) (*Todo, error)
	GetAll(ctx context.Context) ([]*Todo, error)
	Update(ctx context.Context, todo *Todo) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// postgresRepository implements Repository interface for PostgreSQL
type postgresRepository struct {
	db *sqlx.DB
}

// NewRepository creates a new todo repository
func NewRepository(db *sqlx.DB) Repository {
	return &postgresRepository{db: db}
}

// Create inserts a new todo into the database
func (r *postgresRepository) Create(ctx context.Context, todo *Todo) error {
	query := `
		INSERT INTO todos (id, title, description, is_done, created_at, updated_at)
		VALUES (:id, :title, :description, :is_done, :created_at, :updated_at)
	`
	
	_, err := r.db.NamedExecContext(ctx, query, todo)
	if err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}
	
	return nil
}

// GetByID retrieves a todo by its ID
func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Todo, error) {
	var todo Todo
	query := `
		SELECT id, title, description, is_done, created_at, updated_at
		FROM todos
		WHERE id = $1
	`
	
	err := r.db.GetContext(ctx, &todo, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("todo with id %s not found", id)
		}
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	
	return &todo, nil
}

// GetAll retrieves all todos from the database
func (r *postgresRepository) GetAll(ctx context.Context) ([]*Todo, error) {
	var todos []*Todo
	query := `
		SELECT id, title, description, is_done, created_at, updated_at
		FROM todos
		ORDER BY created_at DESC
	`
	
	err := r.db.SelectContext(ctx, &todos, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}
	
	return todos, nil
}

// Update updates an existing todo
func (r *postgresRepository) Update(ctx context.Context, todo *Todo) error {
	query := `
		UPDATE todos
		SET title = :title, description = :description, is_done = :is_done, updated_at = :updated_at
		WHERE id = :id
	`
	
	result, err := r.db.NamedExecContext(ctx, query, todo)
	if err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %s not found", todo.ID)
	}
	
	return nil
}

// Delete removes a todo from the database
func (r *postgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM todos WHERE id = $1`
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("todo with id %s not found", id)
	}
	
	return nil
}
