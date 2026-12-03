package handlers

import (
	"net/http"

	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type AuthHandler struct {
	Auth *services.AuthService
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewAuthHandler(auth *services.AuthService) *AuthHandler {
	return &AuthHandler{Auth: auth}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "POST")
		return
	}

	var data RegisterRequest

	if !ReadJSON(w, r, &data) {
		return
	}

	user, err := h.Auth.Register(
		r.Context(),
		data.Username,
		data.Email,
		data.Password,
	)

	SendResult(w, 201, user, err)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "POST")
		return
	}

	var data LoginRequest

	if !ReadJSON(w, r, &data) {
		return
	}

	token, err := h.Auth.Login(
		r.Context(),
		data.Email,
		data.Password,
	)

	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, 200, map[string]any{
		"token":     token,
		"tokenType": "Bearer",
		"expiresIn": 3600,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	claims, ok := middleware.ClaimsFromContext(r.Context())

	if !ok {
		response.Error(w, 401, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	user, err := h.Auth.GetUser(r.Context(), claims.UserID)

	SendResult(w, 200, user, err)
}
