package handlers

import (
	"fmt"
	"net/http"
)

func SecureUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get the email from context
	email, ok := r.Context().Value("email").(string)
	if !ok || email == "" {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"User not authenticated"}`))
		return
	}

	// Optional: you can include other info like access token expiry if stored in context
	accessTokenExpiry, _ := r.Context().Value("access_expiry").(int64)

	// Build response JSON
	resp := fmt.Sprintf(`{
        "status": 200,
        "message": "Access granted",
        "email": "%s",
        "expires_at": %d
    }`, email, accessTokenExpiry)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(resp))
}
