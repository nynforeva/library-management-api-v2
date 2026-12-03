package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"library-management-api/internal/response"
)

type HealthHandler struct {
	DB *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{DB: db}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	response.Success(w, 200, map[string]string{
		"status": "UP",
	})
}

func (h *HealthHandler) HealthDB(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.DB.PingContext(ctx); err != nil {
		response.Error(w, 503, "DATABASE_UNAVAILABLE", "База данных недоступна")
		return
	}

	response.Success(w, 200, map[string]string{
		"database": "UP",
	})
}
