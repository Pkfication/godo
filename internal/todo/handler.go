package todo

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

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
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	todo, err := h.service.CreateTodo(r.Context(), &req)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Failed to create todo", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusCreated, todo)
}

// GetTodos handles GET /todos
func (h *Handler) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.GetTodos(r.Context())
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get todos", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, todos)
}

// GetTodo handles GET /todos/{id}
func (h *Handler) GetTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid todo ID", err.Error())
		return
	}

	todo, err := h.service.GetTodo(r.Context(), id)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			h.writeErrorResponse(w, http.StatusNotFound, "Todo not found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to get todo", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, todo)
}

// UpdateTodo handles PUT /todos/{id}
func (h *Handler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid todo ID", err.Error())
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	todo, err := h.service.UpdateTodo(r.Context(), id, &req)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			h.writeErrorResponse(w, http.StatusNotFound, "Todo not found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusBadRequest, "Failed to update todo", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, todo)
}

// DeleteTodo handles DELETE /todos/{id}
func (h *Handler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid todo ID", err.Error())
		return
	}

	err = h.service.DeleteTodo(r.Context(), id)
	if err != nil {
		if err.Error() == fmt.Sprintf("todo with id %s not found", id) {
			h.writeErrorResponse(w, http.StatusNotFound, "Todo not found", err.Error())
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete todo", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// writeJSONResponse writes a JSON response
func (h *Handler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// writeErrorResponse writes an error response
func (h *Handler) writeErrorResponse(w http.ResponseWriter, statusCode int, error, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := ErrorResponse{
		Error:   error,
		Message: message,
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode error response", http.StatusInternalServerError)
	}
}
