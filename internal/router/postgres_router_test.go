package router

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"library-management-api/internal/models"
	"library-management-api/internal/services"
)

func TestPostgresHTTP(t *testing.T) {
	secret := "test-secret-key-12345678901234567890"

	auth, err := services.NewAuthService(nil, secret)

	if err != nil {
		t.Fatal(err)
	}

	handler := NewPostgresRouter(nil, auth, nil)

	userToken, err := auth.GenerateToken(&models.User{
		ID:   1,
		Role: models.RoleUser,
	})

	if err != nil {
		t.Fatal(err)
	}

	expired := services.Claims{
		UserID: 1,
		Role:   models.RoleUser,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "library-management-api",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}

	expiredToken, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		expired,
	).SignedString([]byte(secret))

	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		method string
		url    string
		token  string
		status int
	}{
		{"Health", "GET", "/api/health", "", 200},
		{"MissingToken", "GET", "/api/books", "", 401},
		{"InvalidToken", "GET", "/api/books", "invalid", 401},
		{"ExpiredToken", "GET", "/api/books", expiredToken, 401},
		{"ForbiddenBook", "POST", "/api/books", userToken, 403},
		{"ForbiddenReaders", "GET", "/api/readers", userToken, 403},
		{"UnknownRoute", "GET", "/api/unknown", "", 404},
		{"WrongMethod", "DELETE", "/api/health", "", 405},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(test.method, test.url, nil)

			if test.token != "" {
				req.Header.Set("Authorization", "Bearer "+test.token)
			}

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != test.status {
				t.Fatalf(
					"Expected %d, got %d",
					test.status,
					rec.Code,
				)
			}

			if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Fatal("Expected JSON response")
			}
		})
	}
}
