package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

const testReleaseID = "0.0.1"

func TestHealthLiveness(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, nil, repository, newTestSettings("http://localhost", testReleaseID))

	for _, path := range []string{"/health", "/api/v1/health?check_type=liveness"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("%s status = %d, want %d", path, response.Code, http.StatusOK)
		}
		if got := response.Header().Get("Content-Type"); got != "application/health+json" {
			t.Errorf("%s content type = %q", path, got)
		}
		var body models.HealthResponse
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatalf("decode liveness response: %v", err)
		}
		if body.Status != models.HealthPass || body.Version != "v1" || body.ReleaseID != testReleaseID {
			t.Errorf("%s response = %+v", path, body)
		}
		if body.Checks != nil || body.Notes != nil {
			t.Errorf("%s liveness response included readiness fields: %+v", path, body)
		}
	}
}

func TestHealthReadiness(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, nil, repository, newTestSettings("http://localhost", testReleaseID))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health?check_type=readiness", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("readiness status = %d, want %d", response.Code, http.StatusOK)
	}
	var body models.HealthResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode readiness response: %v", err)
	}
	if body.Status != models.HealthPass || body.Notes != nil {
		t.Fatalf("unexpected readiness response: %+v", body)
	}
	if check := body.Checks["datastore:health"]; check.Status != models.HealthPass || check.ComponentType != "datastore" {
		t.Fatalf("unexpected datastore check: %+v", check)
	}
}

func TestHealthReadinessFailsWhenDatabaseIsUnavailable(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, unavailableHealthChecker{}, repository, nil, newTestSettings("http://localhost", testReleaseID))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health?check_type=readiness", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	var body models.HealthResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed readiness response: %v", err)
	}
	if body.Status != models.HealthFail || body.Notes != nil {
		t.Fatalf("unexpected failed readiness response: %+v", body)
	}
	if check := body.Checks["datastore:health"]; check.Status != models.HealthFail {
		t.Fatalf("datastore status = %q, want %q", check.Status, models.HealthFail)
	}
}

func TestHealthRejectsInvalidCheckType(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, nil, repository, newTestSettings("http://localhost", testReleaseID))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/health?check_type=other", nil))

	if response.Code != http.StatusBadRequest || response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("invalid check type response: status=%d content-type=%q", response.Code, response.Header().Get("Content-Type"))
	}
	var problem models.ProblemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("decode validation problem: %v", err)
	}
	if problem.Title != "The request was invalid." || len(problem.Errors) != 1 || problem.Errors[0].Pointer != "#/check_type" {
		t.Fatalf("unexpected validation problem: %+v", problem)
	}
}

type unavailableHealthChecker struct{}

func (unavailableHealthChecker) CheckHealth(context.Context) error {
	return errors.New("database unavailable")
}

var _ ports.HealthChecker = unavailableHealthChecker{}
