package middlewares

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

type fakeVerifier struct {
	principal ports.Principal
	err       error
}

func (f fakeVerifier) Verify(ctx context.Context, rawToken string) (ports.Principal, error) {
	return f.principal, f.err
}

func TestRequireScopes(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, present := PrincipalFromContext(r.Context())
		if !present {
			t.Error("principal missing from context")
		}
		if principal.Subject != "user-1" {
			t.Errorf("subject = %q, want %q", principal.Subject, "user-1")
		}
		w.WriteHeader(http.StatusOK)
	})

	t.Run("missing token returns 401", func(t *testing.T) {
		handler := RequireScopes(fakeVerifier{err: errors.New("not called")}, "users:read")(ok)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/users", nil))

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
		if got := rec.Header().Get("WWW-Authenticate"); got != "Bearer" {
			t.Fatalf("WWW-Authenticate = %q, want %q", got, "Bearer")
		}
	})

	t.Run("invalid token returns 401", func(t *testing.T) {
		handler := RequireScopes(fakeVerifier{err: errors.New("bad token")}, "users:read")(ok)
		request := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		request.Header.Set("Authorization", "Bearer invalid")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("insufficient scopes returns 403", func(t *testing.T) {
		verifier := fakeVerifier{principal: ports.Principal{Subject: "user-1", Scopes: []string{"users:read"}}}
		handler := RequireScopes(verifier, "users:write")(ok)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/users", nil)
		request.Header.Set("Authorization", "Bearer token")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
		}
		if got, want := rec.Header().Get("WWW-Authenticate"), `Bearer scope="users:write"`; got != want {
			t.Fatalf("WWW-Authenticate = %q, want %q", got, want)
		}
	})

	t.Run("sufficient scopes reaches the handler", func(t *testing.T) {
		verifier := fakeVerifier{principal: ports.Principal{Subject: "user-1", Scopes: []string{"users:read"}}}
		handler := RequireScopes(verifier, "users:read")(ok)
		request := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		request.Header.Set("Authorization", "Bearer token")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}
