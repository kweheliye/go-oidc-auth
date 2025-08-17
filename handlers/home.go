package handlers

import (
	"go-oidc-auth/config"
	"html/template"
	"net/http"
)

type HomePage struct {
	BasePath string
}

func HandleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl := template.Must(template.ParseFiles("templates/welcome.html"))

	pageData := HomePage{
		BasePath: config.BasePath,
	}

	err := tmpl.Execute(w, pageData)
	if err != nil {
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
