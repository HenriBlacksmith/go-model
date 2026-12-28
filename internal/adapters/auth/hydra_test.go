package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

type jwksServer struct {
	mu         sync.Mutex
	privateKey *rsa.PrivateKey
	key        *rsa.PublicKey
	kid        string
	fail       bool
}

func newJwksServer(t *testing.T) *jwksServer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return &jwksServer{privateKey: key, key: &key.PublicKey, kid: "test-key"}
}

func (s *jwksServer) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.fail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		document := map[string]any{
			"keys": []map[string]string{{
				"kty": "RSA",
				"kid": s.kid,
				"n":   base64.RawURLEncoding.EncodeToString(s.key.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big65537()),
			}},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(document)
	}
}

func (s *jwksServer) rotate(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	s.mu.Lock()
	s.privateKey = key
	s.key = &key.PublicKey
	s.kid = "rotated-key"
	s.mu.Unlock()
	return key
}

func big65537() []byte {
	return []byte{0x01, 0x00, 0x01}
}

func (s *jwksServer) signingKey() *rsa.PrivateKey {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.privateKey
}

func signToken(t *testing.T, key *rsa.PrivateKey, header, payload string) string {
	t.Helper()
	signingInput := base64.RawURLEncoding.EncodeToString([]byte(header)) +
		"." + base64.RawURLEncoding.EncodeToString([]byte(payload))
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func newTestVerifier(serverURL string) *Verifier {
	return NewVerifier(VerifierConfig{
		Issuer:     "http://127.0.0.1:4444/",
		JWKSURL:    serverURL,
		ScopeClaim: "scp",
	})
}

func defaultHeader() string {
	return `{"alg":"RS256","kid":"test-key"}`
}

func jsonInt64(value int64) string {
	return strconv.FormatInt(value, 10)
}

func TestVerifierValidToken(t *testing.T) {
	server := newJwksServer(t)
	api := httptest.NewServer(server.handler())
	defer api.Close()

	verifier := newTestVerifier(api.URL)
	payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
		jsonInt64(time.Now().Add(time.Hour).Unix()) + `,"scp":"users:read users:write"}`
	token := signToken(t, server.signingKey(), defaultHeader(), payload)

	principal, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() = %v, want nil", err)
	}
	if principal.Subject != "user-1" {
		t.Fatalf("subject = %q, want %q", principal.Subject, "user-1")
	}
	if len(principal.Scopes) != 2 {
		t.Fatalf("scopes = %v, want two entries", principal.Scopes)
	}
}

func TestVerifierArrayScopeClaim(t *testing.T) {
	server := newJwksServer(t)
	api := httptest.NewServer(server.handler())
	defer api.Close()

	verifier := newTestVerifier(api.URL)
	payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
		jsonInt64(time.Now().Add(time.Hour).Unix()) + `,"scp":["users:read"]}`
	token := signToken(t, server.signingKey(), defaultHeader(), payload)

	principal, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() = %v, want nil", err)
	}
	if len(principal.Scopes) != 1 || principal.Scopes[0] != "users:read" {
		t.Fatalf("scopes = %v, want [users:read]", principal.Scopes)
	}
}

func TestVerifierRejections(t *testing.T) {
	tests := map[string]struct {
		token func(t *testing.T, server *jwksServer) string
	}{
		"expired": {
			token: func(t *testing.T, server *jwksServer) string {
				payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
					jsonInt64(time.Now().Add(-time.Hour).Unix()) + `,"scp":"users:read"}`
				return signToken(t, server.signingKey(), defaultHeader(), payload)
			},
		},
		"wrong issuer": {
			token: func(t *testing.T, server *jwksServer) string {
				payload := `{"iss":"http://evil.example/","sub":"user-1","exp":` +
					jsonInt64(time.Now().Add(time.Hour).Unix()) + `,"scp":"users:read"}`
				return signToken(t, server.signingKey(), defaultHeader(), payload)
			},
		},
		"wrong signature": {
			token: func(t *testing.T, server *jwksServer) string {
				rogue, err := rsa.GenerateKey(rand.Reader, 2048)
				if err != nil {
					t.Fatalf("generate RSA key: %v", err)
				}
				payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
					jsonInt64(time.Now().Add(time.Hour).Unix()) + `,"scp":"users:read"}`
				return signToken(t, rogue, defaultHeader(), payload)
			},
		},
		"unsupported algorithm": {
			token: func(t *testing.T, server *jwksServer) string {
				payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
					jsonInt64(time.Now().Add(time.Hour).Unix()) + `}`
				return signToken(t, server.signingKey(), `{"alg":"none","kid":"test-key"}`, payload)
			},
		},
		"unknown key id": {
			token: func(t *testing.T, server *jwksServer) string {
				payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
					jsonInt64(time.Now().Add(time.Hour).Unix()) + `}`
				return signToken(t, server.signingKey(), `{"alg":"RS256","kid":"other-key"}`, payload)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := newJwksServer(t)
			api := httptest.NewServer(server.handler())
			defer api.Close()

			verifier := newTestVerifier(api.URL)
			_, err := verifier.Verify(context.Background(), tt.token(t, server))
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("Verify() = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestVerifierKeyRotation(t *testing.T) {
	server := newJwksServer(t)
	api := httptest.NewServer(server.handler())
	defer api.Close()

	verifier := newTestVerifier(api.URL)
	newKey := server.rotate(t)

	payload := `{"iss":"http://127.0.0.1:4444/","sub":"user-1","exp":` +
		jsonInt64(time.Now().Add(time.Hour).Unix()) + `}`
	token := signToken(t, newKey, `{"alg":"RS256","kid":"rotated-key"}`, payload)

	if _, err := verifier.Verify(context.Background(), token); err != nil {
		t.Fatalf("Verify() after rotation = %v, want nil", err)
	}
}
