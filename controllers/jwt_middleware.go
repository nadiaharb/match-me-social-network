package controllers

import (
	"context"
	"log"
	"match-me-web/models"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

type contextKey string

const UserCtx contextKey = "UserContext"

type ContextValues struct {
	UserID int
	// Add other fields as necessary
}

func JwtMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			if err == http.ErrNoCookie {
				log.Println("No token cookie found")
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

		ctx := context.WithValue(r.Context(), UserCtx, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func JwtMiddlewareGraphql(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header or cookie
		var tokenStr string

		// Check Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenStr = parts[1]
			}
		}

		// Fallback to cookie if no token in header
		if tokenStr == "" {
			cookie, err := r.Cookie("token")
			if err != nil {
				if err == http.ErrNoCookie {
					http.Error(w, "Unauthorized: No token provided", http.StatusUnauthorized)
					return
				}
				http.Error(w, "Bad request: Failed to retrieve cookie", http.StatusBadRequest)
				return
			}
			tokenStr = cookie.Value
		}

		// Validate the token
		claims := &models.Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil {
			if err == jwt.ErrSignatureInvalid {
				http.Error(w, "Unauthorized: Invalid token signature", http.StatusUnauthorized)
			} else {
				http.Error(w, "Bad request: Token parsing error", http.StatusBadRequest)
			}
			return
		}

		if !token.Valid {
			http.Error(w, "Unauthorized: Token is not valid", http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), UserCtx, claims)

		// Proceed with the next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
