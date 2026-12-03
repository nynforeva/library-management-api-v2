package middleware

import (
	"net/http"

	"library-management-api/internal/response"
)

func Authorization(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())

			if !ok {
				response.Error(w, 401, "UNAUTHORIZED", "Требуется авторизация")
				return
			}

			for _, role := range roles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Error(w, 403, "FORBIDDEN", "Недостаточно прав доступа")
		})
	}
}
