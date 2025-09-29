package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// User represents a user
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest represents the request payload for creating a user
type CreateUserRequest struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required,min=1,max=255"`
}

// UpdateUserRequest represents the request payload for updating a user
type UpdateUserRequest struct {
	Email *string `json:"email,omitempty" validate:"omitempty,email"`
	Name  *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
}

// Service defines the interface for user business logic
type Service interface {
	CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error)
	GetUser(ctx context.Context, id uuid.UUID) (*User, error)
	GetUsers(ctx context.Context) ([]*User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

// userService implements Service interface
type userService struct {
	// In a real application, you would inject a repository here
}

// NewService creates a new user service
func NewService() Service {
	return &userService{}
}

// CreateUser creates a new user
func (s *userService) CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error) {
	// Validate request
	if req.Email == "" {
		return nil, fmt.Errorf("email is required")
	}
	
	if req.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	now := time.Now()
	user := &User{
		ID:        uuid.New(),
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// In a real application, you would save to database here
	// For now, we'll just return the user

	return user, nil
}

// GetUser retrieves a user by ID
func (s *userService) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
	// In a real application, you would fetch from database here
	// For now, return a mock user
	return &User{
		ID:        id,
		Email:     "user@example.com",
		Name:      "John Doe",
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}, nil
}

// GetUsers retrieves all users
func (s *userService) GetUsers(ctx context.Context) ([]*User, error) {
	// In a real application, you would fetch from database here
	// For now, return mock users
	users := []*User{
		{
			ID:        uuid.New(),
			Email:     "user1@example.com",
			Name:      "User One",
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Email:     "user2@example.com",
			Name:      "User Two",
			CreatedAt: time.Now().Add(-12 * time.Hour),
			UpdatedAt: time.Now(),
		},
	}

	return users, nil
}

// UpdateUser updates an existing user
func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*User, error) {
	// Get existing user
	user, err := s.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Update fields if provided
	if req.Email != nil {
		if *req.Email == "" {
			return nil, fmt.Errorf("email cannot be empty")
		}
		user.Email = *req.Email
	}

	if req.Name != nil {
		if *req.Name == "" {
			return nil, fmt.Errorf("name cannot be empty")
		}
		user.Name = *req.Name
	}

	user.UpdatedAt = time.Now()

	// In a real application, you would save to database here

	return user, nil
}

// DeleteUser deletes a user
func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	// In a real application, you would delete from database here
	// For now, just return nil (success)
	return nil
}
