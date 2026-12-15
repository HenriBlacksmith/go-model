package middlewares

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuditLoggingRecordsRequest(t *testing.T) {
	var output bytes.Buffer
	logger := NewAuditLogger(&output)
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	handler := CorrelationID(AuditLogging(next, logger))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/users?page=2", nil)
	request.RemoteAddr = "127.0.0.1:54321"
	request.Header.Set(CorrelationIDHeader, "trace-123")
	request.Header.Set("User-Agent", "middleware-test")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("response status = %d, want %d", response.Code, http.StatusCreated)
	}
	var entry map[string]any
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatalf("decode audit log: %v", err)
	}
	if entry["http.request.method"] != http.MethodPost ||
		entry["http.request.id"] != "trace-123" ||
		entry["http.response.status_code"] != float64(http.StatusCreated) ||
		entry["url.path"] != "/api/v1/users" ||
		entry["url.query"] != "page=2" ||
		entry["client.address"] != "127.0.0.1" ||
		entry["client.port"] != float64(54321) ||
		entry["user_agent.original"] != "middleware-test" {
		t.Fatalf("audit log is missing request fields: %+v", entry)
	}
	if entry["@timestamp"] == nil || entry["event.outcome"] != "success" {
		t.Fatalf("audit log is missing common fields: %+v", entry)
	}
}

func TestAuditLoggingSkipsExcludedPath(t *testing.T) {
	var output bytes.Buffer
	handler := AuditLogging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), NewAuditLogger(&output), "/api/v1/health")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))

	if output.Len() != 0 {
		t.Fatalf("excluded request produced audit output: %s", output.String())
	}
}
