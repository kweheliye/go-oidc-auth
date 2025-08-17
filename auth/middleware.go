package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v4"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			http.Error(w, "Authentication required - Please log in to access this resource", http.StatusUnauthorized)
			return
		}

		// Expecting format: "Bearer <token>"
		var bearer string
		fmt.Sscanf(tokenString, "Bearer %s", &bearer)

		token, _, err := new(jwt.Parser).ParseUnverified(bearer, jwt.MapClaims{})
		if err != nil {
			http.Error(w, "Authentication failed - Invalid or expired token, please log in again", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentication failed - Invalid user information in token", http.StatusUnauthorized)
			return
		}
		// Add email to context
		ctx := context.WithValue(r.Context(), "email", claims["email"])
		next(w, r.WithContext(ctx))
	}
}
