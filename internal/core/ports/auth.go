package ports

import "context"

// Principal is the authenticated identity extracted from a validated access token.
type Principal struct {
	Subject string
	Scopes  []string
}

// TokenVerifier validates a raw bearer access token and returns its principal.
type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (Principal, error)
}
