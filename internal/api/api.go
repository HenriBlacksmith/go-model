// Package api wires the HTTP routes of go-model, mirroring the python-model FastAPI app.
package api

import (
	"net/http"
	"strings"

	"github.com/HenriBlacksmith/go-model/internal/core/ports"
	"github.com/HenriBlacksmith/go-model/internal/core/users"
)

// New returns the root HTTP handler with the health and user routes mounted.
func New(repository ports.UserRepository, baseURL string) http.Handler {
	baseURL = strings.TrimRight(baseURL, "/")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /api/v1/health", healthHandler)

	handler := userHandler{
		users:   users.NewService(repository),
		baseURL: baseURL,
	}
	mux.HandleFunc("POST /api/v1/users", handler.createUser)
	mux.HandleFunc("GET /api/v1/users", handler.listUsers)
	mux.HandleFunc("GET /api/v1/users/{id}", handler.getUser)
	mux.HandleFunc("PUT /api/v1/users/{id}", handler.updateUser)
	mux.HandleFunc("DELETE /api/v1/users/{id}", handler.deleteUser)
	return mux
}
