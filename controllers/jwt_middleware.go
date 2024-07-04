package controllers

import (
	"context"
	"match-me-web/internal"
	"match-me-web/models"
	"net/http"

	"github.com/golang-jwt/jwt/v4"
)

type contextKey string

const userCtx contextKey = "UserContext"

type ContextValues struct {
	UserID int
	// Add other fields as necessary
}

func JwtMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			if err == http.ErrNoCookie {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		tokenStr := cookie.Value

		claims := &models.Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})
		if err != nil {
			if err == jwt.ErrSignatureInvalid {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if !token.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// Put the user ID in the context
		ctx := context.WithValue(r.Context(), userCtx, claims)
		internal.Logger.Printf("ID to be loaded in: %v", claims.UserID)

		// Call the next handler with the new context
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
