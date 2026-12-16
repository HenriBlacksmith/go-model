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

type Settings struct {
	BaseURL           string
	DefaultPageSize   int
	ReleaseID         string
	AuditEnabled      bool
	AuditExcludePaths []string
}

// New returns the root HTTP handler with health, user, and user-event routes mounted.
func New(repository ports.UserRepository, healthChecker ports.HealthChecker, eventSource ports.UserEventSource, settings Settings) http.Handler {
	mux := http.NewServeMux()
	healthHandler := handlers.NewHealthHandler(healthChecker, settings.ReleaseID)
	mux.Handle("GET /health", healthHandler)
	mux.Handle("GET /api/v1/health", healthHandler)

	userHandler := handlers.NewUsersHandler(users.NewService(repository), settings.BaseURL, settings.DefaultPageSize)
	mux.HandleFunc("POST /api/v1/users", userHandler.CreateUser)
	mux.HandleFunc("GET /api/v1/users", userHandler.ListUsers)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetUser)
	mux.HandleFunc("PUT /api/v1/users/{id}", userHandler.UpdateUser)
	mux.HandleFunc("DELETE /api/v1/users/{id}", userHandler.DeleteUser)
	mux.Handle("GET /api/v1/user-events", handlers.NewUserEventsHandler(eventSource))
	mux.HandleFunc("/api/v1/health", handlers.MethodNotAllowedHandler("GET, HEAD"))
	mux.HandleFunc("/api/v1/users", handlers.MethodNotAllowedHandler("GET, HEAD, POST"))
	mux.HandleFunc("/api/v1/users/{id}", handlers.MethodNotAllowedHandler("GET, HEAD, PUT, DELETE"))
	mux.HandleFunc("/api/v1/user-events", handlers.MethodNotAllowedHandler("GET, HEAD"))
	mux.HandleFunc("/health", handlers.MethodNotAllowedHandler("GET, HEAD"))
	mux.HandleFunc("/", handlers.NotFoundHandler)

	var next http.Handler = mux
	if settings.AuditEnabled {
		next = middlewares.AuditLogging(mux, slog.Default(), settings.AuditExcludePaths...)
	}
	errorHandled := middlewares.ErrorHandling(next, slog.Default())

	return middlewares.CorrelationID(errorHandled)
}
