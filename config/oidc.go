package config

import (
	"context"
	"go-oidc-auth/env"
	"log"

	"github.com/coreos/go-oidc"
	"golang.org/x/oauth2"
)

var (
	ClientID     string
	ClientSecret string
	RedirectURL  string
	IssuerURL    string

	Provider     *oidc.Provider
	OAuth2Config oauth2.Config
)

func InitOIDC() {
	// Load configuration from environment variables
	ClientID = env.GetString("CLIENT_ID", "your_client_id")
	ClientSecret = env.GetString("CLIENT_SECRET", "your_client_secret")
	RedirectURL = env.GetString("REDIRECT_URL", "your_redirect_url")
	IssuerURL = env.GetString("ISSUER_URL", "https://your-cognito-domain.auth.region.amazoncognito.com/your-user-pool-id")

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
