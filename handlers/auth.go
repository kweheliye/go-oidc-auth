package handlers

import (
	"context"
	"fmt"
	"go-oidc-auth/config"
	"net/http"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/oauth2"
)

type ClaimsPage struct {
	AccessToken string
	IDToken     string
	Claims      jwt.MapClaims
	BasePath    string
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	state := "state"
	url := config.OAuth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusFound)
}

func HandleCallback(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	code := r.URL.Query().Get("code")

	rawToken, err := config.OAuth2Config.Exchange(ctx, code)
	if err != nil {
		http.Error(w, "Failed to exchange token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	accessToken := rawToken.AccessToken
	idTokenRaw := rawToken.Extra("id_token")
	if idTokenRaw == nil {
		http.Error(w, "id_token missing", http.StatusInternalServerError)
		return
	}
	idToken := idTokenRaw.(string)

	// Parse ID token to extract claims
	token, _, err := new(jwt.Parser).ParseUnverified(idToken, jwt.MapClaims{})
	if err != nil {
		http.Error(w, "Failed to parse ID token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "Invalid token claims", http.StatusInternalServerError)
		return
	}

	authTime, _ := claims["auth_time"]
	exp, _ := claims["exp"]
	iat, _ := claims["iat"]

	// Build JSON response
	resp := fmt.Sprintf(`{
        "access_token": "%s",
        "id_token": "%s",
        "auth_time": "%v",
        "expires_at": "%v",
        "issued_at": "%v",
        "claims": %v
    }`, accessToken, idToken, authTime, exp, iat, claims)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(resp))
}

func HandleLogout(w http.ResponseWriter, r *http.Request) {
	// Clear session/cookies if needed
	http.Redirect(w, r, config.BasePath, http.StatusFound)
}
