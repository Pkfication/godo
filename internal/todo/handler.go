package todo

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"todo-api/pkg/response"
)

// Handler handles HTTP requests for todos
type Handler struct {
	service Service
}

// NewHandler creates a new todo handler
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers all todo routes
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/todos", func(r chi.Router) {
		r.Post("/", h.CreateTodo)
		r.Get("/", h.GetTodos)
		r.Get("/{id}", h.GetTodo)
		r.Put("/{id}", h.UpdateTodo)
		r.Delete("/{id}", h.DeleteTodo)
	})
}

// CreateTodo handles POST /todos
func (h *Handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteValidationError(w, "Invalid JSON")
		return
	}

	todo, err := h.service.CreateTodo(r.Context(), &req)
	if err != nil {
		response.WriteValidationError(w, err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusCreated, todo)
}

// GetTodos handles GET /todos
func (h *Handler) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.GetTodos(r.Context())
	if err != nil {
		response.WriteInternalError(w, err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, todos)
}

// GetTodo handles GET /todos/{id}
func (h *Handler) GetTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteValidationError(w, "Invalid todo ID")
		return
	}

	todo, err := h.service.GetTodo(r.Context(), id)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			response.WriteNotFound(w, "Todo")
			return
		}
		response.WriteInternalError(w, err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, todo)
}

// UpdateTodo handles PUT /todos/{id}
func (h *Handler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteValidationError(w, "Invalid todo ID")
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteValidationError(w, "Invalid JSON")
		return
	}

	todo, err := h.service.UpdateTodo(r.Context(), id, &req)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			response.WriteNotFound(w, "Todo")
			return
		}
		response.WriteValidationError(w, err.Error())
		return
	}

	response.WriteSuccess(w, http.StatusOK, todo)
}

// DeleteTodo handles DELETE /todos/{id}
func (h *Handler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.WriteValidationError(w, "Invalid todo ID")
		return
	}

	err = h.service.DeleteTodo(r.Context(), id)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			response.WriteNotFound(w, "Todo")
			return
		}
		response.WriteInternalError(w, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

