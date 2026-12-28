package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

type rejectingVerifier struct{}

func (rejectingVerifier) Verify(ctx context.Context, rawToken string) (ports.Principal, error) {
	return ports.Principal{}, errors.New("invalid authentication token")
}

var _ ports.TokenVerifier = rejectingVerifier{}

func TestAuthEnabledProtectsUserRoutes(t *testing.T) {
	repository := newMemoryRepository()
	settings := newTestSettings("http://example.test", "0.0.1")
	settings.AuthEnabled = true
	handler := New(repository, repository, repository, rejectingVerifier{}, settings)

	// The health routes stay unauthenticated.
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", health.Code, http.StatusOK)
	}

	// User routes require a valid bearer token.
	request := httptest.NewRequest(http.MethodGet, "/api/v1/users?page=1", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("users status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if got := response.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Fatalf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
}
