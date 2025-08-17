package main

import (
	"fmt"
	"go-oidc-auth/auth"
	"go-oidc-auth/config"
	"go-oidc-auth/handlers"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
		// Continue execution even if .env file is not found
		// as environment variables might be set in other ways
	}

	config.InitOIDC()

	// Get base path from environment variable, default to "/" for local development
	basePath := os.Getenv("BASE_PATH")
	if basePath == "" {
		basePath = "/"
	} else if basePath != "/" && !strings.HasSuffix(basePath, "/") {
		// Ensure base path ends with a slash if it's not just "/"
		basePath = basePath + "/"
	}

	// Store base path in config for use in templates
	config.BasePath = basePath

	// Register routes with base path
	http.HandleFunc(basePath, handlers.HandleHome)
	http.HandleFunc(basePath+"login", handlers.HandleLogin)
	http.HandleFunc(basePath+"logout", handlers.HandleLogout)
	http.HandleFunc(basePath+"callback", handlers.HandleCallback)
	http.HandleFunc(basePath+"secure", auth.AuthMiddleware(handlers.SecureUserHandler))

	fmt.Printf("Server running on http://localhost:8080%s\n", basePath)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
