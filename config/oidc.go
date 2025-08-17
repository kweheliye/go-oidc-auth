package config

import (
	"context"
	"log"
	"os"

	"github.com/coreos/go-oidc"
	"golang.org/x/oauth2"
)

var (
	ClientID     string
	ClientSecret string
	RedirectURL  string
	IssuerURL    string
	BasePath     string // Base path for URL routing, e.g., "/" for local, "/sandbox/" for sandbox env

	Provider     *oidc.Provider
	OAuth2Config oauth2.Config
)

func InitOIDC() {
	// Load configuration from environment variables
	ClientID = getEnv("CLIENT_ID", "your_client_id")
	ClientSecret = getEnv("CLIENT_SECRET", "your_client_secret")
	RedirectURL = getEnv("REDIRECT_URL", "http://localhost:8080/callback")
	IssuerURL = getEnv("ISSUER_URL", "https://your-cognito-domain.auth.region.amazoncognito.com/your-user-pool-id")

	var err error
	Provider, err = oidc.NewProvider(context.Background(), IssuerURL)
	if err != nil {
		log.Fatalf("Failed to create OIDC provider: %v", err)
	}

	OAuth2Config = oauth2.Config{
		ClientID:     ClientID,
		ClientSecret: ClientSecret,
		RedirectURL:  RedirectURL,
		Endpoint:     Provider.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "openid", "email"},
	}
}

// getEnv retrieves the value of the environment variable named by the key
// If the variable is not present, it returns the defaultValue
func getEnv(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return value
}
