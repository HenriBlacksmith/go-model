// Package api wires the HTTP routes of go-model, mirroring the python-model FastAPI app.
package api

import (
	"log/slog"
	"net/http"

	"github.com/HenriBlacksmith/go-model/internal/api/handlers"
	"github.com/HenriBlacksmith/go-model/internal/api/middlewares"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
	"github.com/HenriBlacksmith/go-model/internal/core/users"
)

// New returns the root HTTP handler with the health and user routes mounted.
func New(repository ports.UserRepository, baseURL string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /api/v1/health", handlers.HealthHandler)

	userHandler := handlers.NewUsersHandler(users.NewService(repository), baseURL)
	mux.HandleFunc("POST /api/v1/users", userHandler.CreateUser)
	mux.HandleFunc("GET /api/v1/users", userHandler.ListUsers)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetUser)
	mux.HandleFunc("PUT /api/v1/users/{id}", userHandler.UpdateUser)
	mux.HandleFunc("DELETE /api/v1/users/{id}", userHandler.DeleteUser)

	audited := middlewares.AuditLogging(mux, slog.Default(), "/api/v1/health")
	return middlewares.CorrelationID(audited)
}
