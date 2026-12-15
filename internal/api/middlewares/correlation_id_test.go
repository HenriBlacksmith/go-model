package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"
)

func TestCorrelationIDPreservesIncomingID(t *testing.T) {
	const incomingID = "request-123"
	var contextID string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		contextID = CorrelationIDFromContext(r.Context())
	})
	handler := CorrelationID(next)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(CorrelationIDHeader, incomingID)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if contextID != incomingID {
		t.Fatalf("context correlation ID = %q, want %q", contextID, incomingID)
	}
	if got := response.Header().Get(CorrelationIDHeader); got != incomingID {
		t.Fatalf("response correlation ID = %q, want %q", got, incomingID)
	}
}

func TestCorrelationIDGeneratesWhenMissing(t *testing.T) {
	var contextID string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		contextID = CorrelationIDFromContext(r.Context())
	})
	handler := CorrelationID(next)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if _, err := uuid.Parse(contextID); err != nil {
		t.Fatalf("generated correlation ID %q is invalid: %v", contextID, err)
	}
	if got := response.Header().Get(CorrelationIDHeader); got != contextID {
		t.Fatalf("response correlation ID = %q, want %q", got, contextID)
	}
}
