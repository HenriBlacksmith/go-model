// Package auth implements the TokenVerifier port against an Ory Hydra issuer
// publishing RS256 signing keys through a JWKS endpoint.
package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

// ErrInvalidToken reports a token that failed validation. Callers can test for
// it with errors.Is to distinguish client errors from infrastructure failures.
var ErrInvalidToken = errors.New("invalid authentication token")

type VerifierConfig struct {
	Issuer     string
	JWKSURL    string
	ScopeClaim string
	Audience   string
}

// Verifier validates Hydra-issued JWT access tokens against the keys published
// by the issuer's JWKS endpoint. Keys are cached and refreshed on demand; a
// stale cached key is used when the endpoint is unreachable, so a JWKS outage
// does not take the API down.
type Verifier struct {
	config     VerifierConfig
	client     *http.Client
	minRefresh time.Duration

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func NewVerifier(config VerifierConfig) *Verifier {
	return &Verifier{
		config:     config,
		client:     &http.Client{Timeout: 10 * time.Second},
		minRefresh: 15 * time.Minute,
	}
}

// Verify validates the raw token and returns its principal. It implements ports.TokenVerifier.
func (v *Verifier) Verify(ctx context.Context, rawToken string) (ports.Principal, error) {
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 {
		return ports.Principal{}, fmt.Errorf("%w: malformed JWT", ErrInvalidToken)
	}

	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodeSegment(parts[0], &header); err != nil {
		return ports.Principal{}, fmt.Errorf("%w: malformed JWT header", ErrInvalidToken)
	}
	if header.Alg != "RS256" {
		return ports.Principal{}, fmt.Errorf("%w: unsupported signing algorithm %q", ErrInvalidToken, header.Alg)
	}
	if header.Kid == "" {
		return ports.Principal{}, fmt.Errorf("%w: missing key id", ErrInvalidToken)
	}

	key, err := v.signingKey(ctx, header.Kid)
	if err != nil {
		return ports.Principal{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return ports.Principal{}, fmt.Errorf("%w: malformed JWT signature", ErrInvalidToken)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return ports.Principal{}, fmt.Errorf("%w: signature verification failed", ErrInvalidToken)
	}

	var claims map[string]any
	if err := decodeSegment(parts[1], &claims); err != nil {
		return ports.Principal{}, fmt.Errorf("%w: malformed JWT claims", ErrInvalidToken)
	}

	return v.principalFromClaims(claims)
}

func (v *Verifier) signingKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	key, cached := v.keys[kid]
	fresh := time.Since(v.fetchedAt) < v.minRefresh
	v.mu.RUnlock()
	if cached && fresh {
		return key, nil
	}

	if err := v.refreshKeys(ctx); err != nil {
		if cached {
			return key, nil
		}

		return nil, fmt.Errorf("fetch signing keys: %w", err)
	}

	v.mu.RLock()
	defer v.mu.RUnlock()
	key, cached = v.keys[kid]
	if !cached {
		return nil, fmt.Errorf("no signing key %q", kid)
	}

	return key, nil
}

func (v *Verifier) refreshKeys(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, v.config.JWKSURL, nil)
	if err != nil {
		return err
	}
	response, err := v.client.Do(request)
	if err != nil {
		return err
	}
	defer func() {
		_ = response.Body.Close()
}()

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return fmt.Errorf("JWKS endpoint returned %d: %s", response.StatusCode, body)
	}

	var document struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(response.Body).Decode(&document); err != nil {
		return fmt.Errorf("decode JWKS document: %w", err)
	}

	keys := make(map[string]*rsa.PublicKey, len(document.Keys))
	for _, key := range document.Keys {
		if key.Kty != "RSA" {
			continue
		}
		publicKey, err := rsaKeyFromJWK(key.N, key.E)
		if err != nil {
			continue
		}
		keys[key.Kid] = publicKey
	}

	v.mu.Lock()
	v.keys = keys
	v.fetchedAt = time.Now()

	v.mu.Unlock()

	return nil
}

func (v *Verifier) principalFromClaims(claims map[string]any) (ports.Principal, error) {
	expiry, ok := claims["exp"].(float64)
	if !ok || time.Now().Unix() >= int64(expiry) {
		return ports.Principal{}, fmt.Errorf("%w: token is expired or has no expiry", ErrInvalidToken)
	}
	issuer, ok := claims["iss"].(string)
	if !ok || issuer != v.config.Issuer {
		return ports.Principal{}, fmt.Errorf("%w: unexpected token issuer", ErrInvalidToken)
	}
	if v.config.Audience != "" && !hasAudience(claims["aud"], v.config.Audience) {
		return ports.Principal{}, fmt.Errorf("%w: unexpected token audience", ErrInvalidToken)
	}
	subject, _ := claims["sub"].(string)

	return ports.Principal{
		Subject: subject,
		Scopes:  grantedScopes(claims[v.config.ScopeClaim]),
	}, nil
}

func hasAudience(audience any, expected string) bool {
	switch value := audience.(type) {
	case string:
		return value == expected
	case []any:
		for _, item := range value {
			if entry, ok := item.(string); ok && entry == expected {
				return true
			}
		}
	}
	return false
}

// grantedScopes accepts both a space-separated string claim (Hydra default
// with scope_claim=scp) and a JSON array of strings.
func grantedScopes(claim any) []string {
	switch value := claim.(type) {
	case string:
		return strings.Fields(value)
	case []any:
		scopes := make([]string, 0, len(value))
		for _, item := range value {
			if entry, ok := item.(string); ok {
				scopes = append(scopes, entry)
			}
		}
		return scopes
	}

	return nil
}

func rsaKeyFromJWK(modulus, exponent string) (*rsa.PublicKey, error) {
	n, err := base64.RawURLEncoding.DecodeString(modulus)
	if err != nil {
		return nil, fmt.Errorf("decode modulus: %w", err)
	}
	e, err := base64.RawURLEncoding.DecodeString(exponent)
	if err != nil {
		return nil, fmt.Errorf("decode exponent: %w", err)
	}
	exponentValue := big.NewInt(0).SetBytes(e)
	if !exponentValue.IsInt64() {
		return nil, errors.New("exponent too large")
	}
	return &rsa.PublicKey{N: big.NewInt(0).SetBytes(n), E: int(exponentValue.Int64())}, nil
}

func decodeSegment(segment string, target any) error {
	payload, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return err
	}
	return json.Unmarshal(payload, target)
}
