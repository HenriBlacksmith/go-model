package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	apiModels "github.com/HenriBlacksmith/go-model/internal/api/models"
	coreModels "github.com/HenriBlacksmith/go-model/internal/core/models"
)

type fakeUserEventSource struct {
	events <-chan coreModels.UserEvent
	err    error
}

func (s fakeUserEventSource) SubscribeUserEvents(context.Context) (<-chan coreModels.UserEvent, error) {
	return s.events, s.err
}

func TestUserEventsStreamsServerSentEvent(t *testing.T) {
	events := make(chan coreModels.UserEvent, 1)
	events <- coreModels.UserEvent{Type: coreModels.UserEventCreation}
	close(events)

	handler := NewUserEventsHandler(fakeUserEventSource{events: events})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/user-events", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type = %q, want text/event-stream", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("cache control = %q, want no-cache", got)
	}

	lines := strings.Split(response.Body.String(), "\n")
	if len(lines) < 5 || !strings.HasPrefix(lines[0], "id: ") ||
		lines[1] != "event: creation" || lines[2] != "data: creation" || lines[3] != "" {
		t.Fatalf("unexpected SSE body: %q", response.Body.String())
	}
	id, err := uuid.Parse(strings.TrimPrefix(lines[0], "id: "))
	if err != nil || id == uuid.Nil() {
		t.Fatalf("invalid SSE event id %q: %v", lines[0], err)
	}
}

func TestUserEventsSubscriptionErrorUsesProblemResponse(t *testing.T) {
	handler := NewUserEventsHandler(fakeUserEventSource{err: errors.New("database unavailable")})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/user-events", nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if got := response.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("content type = %q, want application/problem+json", got)
	}
	var problem apiModels.ProblemResponse
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("decode problem response: %v", err)
	}
	if problem.Status != http.StatusInternalServerError || problem.Instance != "/api/v1/user-events" {
		t.Fatalf("unexpected problem response: %+v", problem)
	}
}
