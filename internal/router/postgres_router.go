package router

import (
	"context"
	"database/sql"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

func NewPostgresRouter(
	service *services.PostgresService,
	auth *services.AuthService,
	db *sql.DB,
) http.Handler {
	mux := http.NewServeMux()

	h := handlers.NewPostgresHandler(service)
	a := handlers.NewAuthHandler(auth)
	health := handlers.NewHealthHandler(db)

	public := func(handler http.HandlerFunc) http.Handler {
		return handler
	}

	protected := func(handler http.HandlerFunc) http.Handler {
		return middleware.Authentication(auth)(
			middleware.Authorization(
				models.RoleUser,
				models.RoleAdmin,
			)(handler),
		)
	}

	admin := func(handler http.HandlerFunc) http.Handler {
		return middleware.Authentication(auth)(
			middleware.Authorization(models.RoleAdmin)(handler),
		)
	}

	register := func(pattern string, methods map[string]http.Handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			handler, ok := methods[r.Method]

			if !ok {
				allowed := make([]string, 0)

				for method := range methods {
					allowed = append(allowed, method)
				}

				sort.Strings(allowed)

				handlers.MethodNotAllowed(
					w,
					strings.Join(allowed, ", "),
				)

				return
			}

			handler.ServeHTTP(w, r)
		})
	}

	register("/api/health", map[string]http.Handler{
		"GET": public(health.Health),
	})

	register("/api/health/db", map[string]http.Handler{
		"GET": public(health.HealthDB),
	})

	register("/api/auth/register", map[string]http.Handler{
		"POST": public(a.Register),
	})

	register("/api/auth/login", map[string]http.Handler{
		"POST": public(a.Login),
	})

	register("/api/auth/me", map[string]http.Handler{
		"GET": protected(a.Me),
	})

	register("/api/books", map[string]http.Handler{
		"GET":  protected(h.GetBooks),
		"POST": admin(h.CreateBook),
	})

	register("/api/books/{id}", map[string]http.Handler{
		"GET":    protected(h.GetBook),
		"PUT":    admin(h.UpdateBook),
		"DELETE": admin(h.DeleteBook),
	})

	register("/api/books/search", map[string]http.Handler{
		"GET": protected(h.SearchBooks),
	})

	register("/api/readers", map[string]http.Handler{
		"GET":  admin(h.GetReaders),
		"POST": admin(h.CreateReader),
	})

	register("/api/readers/{id}", map[string]http.Handler{
		"GET":    admin(h.GetReader),
		"PUT":    admin(h.UpdateReader),
		"DELETE": admin(h.DeleteReader),
	})

	register("/api/readers/search", map[string]http.Handler{
		"GET": admin(h.SearchReaders),
	})

	register("/api/readers/{id}/loans", map[string]http.Handler{
		"GET": admin(h.GetReaderLoans),
	})

	register("/api/loans", map[string]http.Handler{
		"GET":  admin(h.GetLoans),
		"POST": admin(h.BorrowBook),
	})

	register("/api/loans/{id}", map[string]http.Handler{
		"GET": admin(h.GetLoan),
	})

	register("/api/loans/{id}/return", map[string]http.Handler{
		"PUT": admin(h.ReturnBook),
	})

	register("/api/loans/active", map[string]http.Handler{
		"GET": admin(h.GetActiveLoans),
	})

	register("/api/statistics", map[string]http.Handler{
		"GET": admin(h.GetStatistics),
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, 404, "ROUTE_NOT_FOUND", "Маршрут не найден")
	})

	return middleware.Logging(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != path.Clean(r.URL.Path) {
				response.Error(w, 404, "ROUTE_NOT_FOUND", "Маршрут не найден")
				return
			}

			ctx, cancel := context.WithTimeout(
				r.Context(),
				10*time.Second,
			)

			defer cancel()

			mux.ServeHTTP(w, r.WithContext(ctx))
		},
	))
}
