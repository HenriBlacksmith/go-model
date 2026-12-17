package middlewares

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	apiModels "github.com/HenriBlacksmith/go-model/internal/api/models"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

type principalContextKey struct{}

// PrincipalFromContext returns the authenticated principal set by RequireScopes.
func PrincipalFromContext(ctx context.Context) (ports.Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(ports.Principal)
	return principal, ok
}

// RequireScopes validates the bearer access token and enforces the given
// scopes before serving the request, mirroring the Python
// Security(get_current_user, scopes=...) dependency.
func RequireScopes(verifier ports.TokenVerifier, scopes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken := bearerToken(r)
			if rawToken == "" {
				writeUnauthorized(w, r, "Missing authentication token.")
				return
			}
			principal, err := verifier.Verify(r.Context(), rawToken)
			if err != nil {
				writeUnauthorized(w, r, "Invalid authentication token.")
				return
			}
			if !hasScopes(principal.Scopes, scopes) {
				writeForbidden(w, r, "Insufficient scopes.", scopes)
				return
			}
			ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}

func hasScopes(granted []string, required []string) bool {
	grantedSet := make(map[string]struct{}, len(granted))
	for _, scope := range granted {
		grantedSet[scope] = struct{}{}
	}
	for _, scope := range required {
		if _, ok := grantedSet[scope]; !ok {
			return false
		}
	}
	return true
}

func writeUnauthorized(w http.ResponseWriter, r *http.Request, detail string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeAuthProblem(w, r, http.StatusUnauthorized, detail)
}

func writeForbidden(w http.ResponseWriter, r *http.Request, detail string, required []string) {
	w.Header().Set("WWW-Authenticate", fmt.Sprintf("Bearer scope=%q", strings.Join(required, " ")))
	writeAuthProblem(w, r, http.StatusForbidden, detail)
}

func writeAuthProblem(w http.ResponseWriter, r *http.Request, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	response := apiModels.ProblemResponse{
		Type:     "about:blank",
		Title:    http.StatusText(status),
		Detail:   detail,
		Status:   status,
		Instance: r.URL.Path,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write authentication problem response: %v", err)
	}
}
