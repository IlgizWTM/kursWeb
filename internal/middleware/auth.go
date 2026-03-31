package middleware

import (
	"context"
	"net/http"

	"gamerant/backend/internal/domain"
	"gamerant/backend/internal/service"
)

func Auth(jwtSvc *service.JWTService, userRepo domain.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ""

			if c, err := r.Cookie("access_token"); err == nil && c.Value != "" {
				token = c.Value
			} else if ah := r.Header.Get("Authorization"); len(ah) > 7 && ah[:7] == "Bearer " {
				token = ah[7:]
			}

			if token == "" {
				next.ServeHTTP(w, r)
				return
			}

			userID, err := jwtSvc.ParseAccessToken(token)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			user, err := userRepo.GetByID(r.Context(), userID)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
