package main

import (
	"fmt"
	"go-oidc-auth/auth"
	"go-oidc-auth/config"
	"go-oidc-auth/handlers"
	"log"
	"net/http"

	_ "github.com/joho/godotenv/autoload"
)

func main() {

	config.InitOIDC()

	// Register routes with base path
	http.HandleFunc("/", handlers.HandleHome)
	http.HandleFunc("/login", handlers.HandleLogin)
	http.HandleFunc("/logout", handlers.HandleLogout)
	http.HandleFunc("/callback", handlers.HandleCallback)
	http.HandleFunc("/secure", auth.AuthMiddleware(handlers.SecureUserHandler))

	fmt.Printf("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
