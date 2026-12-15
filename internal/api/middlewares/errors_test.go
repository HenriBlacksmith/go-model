package middlewares

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
)

func TestErrorHandlingReturnsProblemJSONAndLogsPanic(t *testing.T) {
	var output bytes.Buffer
	logger := NewAuditLogger(&output)
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic(errors.New("unexpected failure"))
	})
	handler := ErrorHandling(next, logger)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/users/123", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("panic response: status=%d content-type=%q", response.Code, response.Header().Get("Content-Type"))
	}
	var problem models.ProblemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	if problem.Type != "about:blank" ||
		problem.Title != "An unexpected error occurred." ||
		problem.Status != http.StatusInternalServerError ||
		problem.Instance != request.URL.Path ||
		problem.Detail != "" {
		t.Fatalf("unexpected problem response: %+v", problem)
	}

	var entry map[string]any
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatalf("decode error log: %v", err)
	}
	if entry["message"] != "Unhandled exception on GET /api/v1/users/123" ||
		entry["error.type"] != "*errors.errorString" ||
		entry["error.message"] != "unexpected failure" ||
		entry["error.stack_trace"] == nil {
		t.Fatalf("unexpected unhandled error log: %+v", entry)
	}
}

func TestErrorHandlingDoesNotReplaceCommittedResponse(t *testing.T) {
	var output bytes.Buffer
	handler := ErrorHandling(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		panic("after response")
	}), NewAuditLogger(&output))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusAccepted || response.Body.Len() != 0 {
		t.Fatalf("committed response was replaced: status=%d body=%q", response.Code, response.Body.String())
	}
}
