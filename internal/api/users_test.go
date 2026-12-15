package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	apiModels "github.com/HenriBlacksmith/go-model/internal/api/models"
	coreModels "github.com/HenriBlacksmith/go-model/internal/core/models"
	"github.com/HenriBlacksmith/go-model/internal/core/users"
)

type memoryRepository struct {
	mu    sync.Mutex
	users map[uuid.UUID]coreModels.User
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{users: make(map[uuid.UUID]coreModels.User)}
}

func (r *memoryRepository) CheckHealth(context.Context) error {
	return nil
}

func (r *memoryRepository) SubscribeUserEvents(context.Context) (<-chan coreModels.UserEvent, error) {
	events := make(chan coreModels.UserEvent)
	close(events)
	return events, nil
}

func (r *memoryRepository) CreateUser(_ context.Context, user coreModels.User) (coreModels.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, current := range r.users {
		if current.Name == user.Name {
			return coreModels.User{}, users.ErrUsernameAlreadyInUse
		}
	}
	now := time.Now().UTC()
	user.CreatedAt, user.UpdatedAt = now, now
	r.users[user.ID] = user
	return user, nil
}

func (r *memoryRepository) GetUser(_ context.Context, id uuid.UUID) (coreModels.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.users[id]
	if !ok {
		return coreModels.User{}, users.ErrUserNotFound
	}
	return user, nil
}

func (r *memoryRepository) ListUsers(_ context.Context, page, pageSize int) ([]coreModels.User, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	all := make([]coreModels.User, 0, len(r.users))
	for _, user := range r.users {
		all = append(all, user)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	total := int64(len(all))
	start := (page - 1) * pageSize
	if start >= len(all) {
		return []coreModels.User{}, total, nil
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (r *memoryRepository) UpdateUser(_ context.Context, id uuid.UUID, name string) (coreModels.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.users[id]
	if !ok {
		return coreModels.User{}, users.ErrUserNotFound
	}
	for otherID, current := range r.users {
		if otherID != id && current.Name == name {
			return coreModels.User{}, users.ErrUsernameAlreadyInUse
		}
	}
	user.Name = name
	user.UpdatedAt = time.Now().UTC()
	r.users[id] = user
	return user, nil
}

func (r *memoryRepository) DeleteUser(_ context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[id]; !ok {
		return users.ErrUserNotFound
	}
	delete(r.users, id)
	return nil
}

func TestUserRoutes(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, repository, newTestSettings("http://example.test", "0.0.1"))

	create := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{"username":"alice"}`))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, create)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d: %s", createResponse.Code, http.StatusCreated, createResponse.Body)
	}
	var created apiModels.UserResponse
	if err := json.NewDecoder(createResponse.Body).Decode(&created); err != nil {
		t.Fatalf("decode created user: %v", err)
	}
	if created.Username != "alice" || created.UserID == uuid.Nil() {
		t.Fatalf("unexpected created user: %+v", created)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+created.UserID.String(), nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK || getResponse.Header().Get("ETag") == "" {
		t.Fatalf("get response status = %d, ETag = %q", getResponse.Code, getResponse.Header().Get("ETag"))
	}
	etag := getResponse.Header().Get("ETag")

	conditionalRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+created.UserID.String(), nil)
	conditionalRequest.Header.Set("If-None-Match", etag)
	conditionalResponse := httptest.NewRecorder()
	handler.ServeHTTP(conditionalResponse, conditionalRequest)
	if conditionalResponse.Code != http.StatusNotModified || conditionalResponse.Body.Len() != 0 {
		t.Fatalf("conditional get status = %d with body %q, want empty 304", conditionalResponse.Code, conditionalResponse.Body.String())
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users?page=1", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, listRequest)
	var listed apiModels.PaginatedResponse[apiModels.UserResponse]
	if err := json.NewDecoder(listResponse.Body).Decode(&listed); err != nil {
		t.Fatalf("decode user list: %v", err)
	}
	if listResponse.Code != http.StatusOK || listed.Total != 1 || len(listed.Data) != 1 {
		t.Fatalf("unexpected list response: status=%d body=%+v", listResponse.Code, listed)
	}
	if listed.PageSize != 10 {
		t.Fatalf("default page size = %d, want 10", listed.PageSize)
	}
	if listed.Links.Self != "http://example.test/api/v1/users?page=1&page_size=10" {
		t.Fatalf("self link = %q", listed.Links.Self)
	}

	update := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+created.UserID.String(), strings.NewReader(`{"username":"alice_updated"}`))
	updateResponse := httptest.NewRecorder()
	handler.ServeHTTP(updateResponse, update)
	var updated apiModels.UserResponse
	if err := json.NewDecoder(updateResponse.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated user: %v", err)
	}
	if updateResponse.Code != http.StatusOK || updated.Username != "alice_updated" {
		t.Fatalf("unexpected update response: status=%d body=%+v", updateResponse.Code, updated)
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+created.UserID.String(), nil)
	deleteResponse := httptest.NewRecorder()
	handler.ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent || deleteResponse.Body.Len() != 0 {
		t.Fatalf("delete response status = %d with body %q", deleteResponse.Code, deleteResponse.Body.String())
	}

	missingRequest := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+created.UserID.String(), nil)
	missingResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingResponse, missingRequest)
	if missingResponse.Code != http.StatusNotFound {
		t.Fatalf("missing user status = %d, want %d", missingResponse.Code, http.StatusNotFound)
	}
}

func TestUserListUsesConfiguredDefaultPageSize(t *testing.T) {
	repository := newMemoryRepository()
	settings := newTestSettings("http://example.test", "0.0.1")
	settings.DefaultPageSize = 3
	handler := New(repository, repository, repository, settings)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/users?page=1", nil))

	var listed apiModels.PaginatedResponse[apiModels.UserResponse]
	if err := json.NewDecoder(response.Body).Decode(&listed); err != nil {
		t.Fatalf("decode user list: %v", err)
	}
	if listed.PageSize != 3 {
		t.Fatalf("default page size = %d, want 3", listed.PageSize)
	}
}

func TestUserRequestValidationAndConflict(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, repository, newTestSettings("http://example.test", "0.0.1"))

	for _, body := range []string{
		`{"username":"AlicE"}`,
		`{"username":"a"}`,
		`{"username":"alice","extra":true}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(body))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusBadRequest || response.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("POST body %s status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
		var problem apiModels.ProblemResponse
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			t.Errorf("decode problem response: %v", err)
			continue
		}
		if problem.Type != "about:blank" ||
			problem.Status != http.StatusBadRequest ||
			problem.Instance != "/api/v1/users" ||
			len(problem.Errors) != 1 {
			t.Errorf("unexpected problem response: %+v", problem)
		}
	}

	for i := 0; i < 2; i++ {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{"username":"alice"}`))
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		want := http.StatusCreated
		if i == 1 {
			want = http.StatusConflict
		}
		if response.Code != want {
			t.Errorf("duplicate create #%d status = %d, want %d", i+1, response.Code, want)
		}
	}

	missingPage := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	missingPageResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingPageResponse, missingPage)
	if missingPageResponse.Code != http.StatusBadRequest {
		t.Fatalf("missing page status = %d, want %d", missingPageResponse.Code, http.StatusBadRequest)
	}
}

func TestUnknownRouteAndMethodUseProblemResponses(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, repository, newTestSettings("http://example.test", "0.0.1"))

	for _, testCase := range []struct {
		method, path, title string
		status              int
	}{
		{method: http.MethodGet, path: "/not-found", title: "Not Found", status: http.StatusNotFound},
		{method: http.MethodPatch, path: "/api/v1/users", title: "Method Not Allowed", status: http.StatusMethodNotAllowed},
	} {
		request := httptest.NewRequest(testCase.method, testCase.path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != testCase.status || response.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("%s %s response: status=%d content-type=%q", testCase.method, testCase.path, response.Code, response.Header().Get("Content-Type"))
		}
		var problem apiModels.ProblemResponse
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			t.Fatalf("decode problem response: %v", err)
		}
		if problem.Title != testCase.title || problem.Status != testCase.status || problem.Instance != testCase.path {
			t.Errorf("unexpected problem response: %+v", problem)
		}
	}
}

func TestUserEventsRoute(t *testing.T) {
	repository := newMemoryRepository()
	handler := New(repository, repository, repository, newTestSettings("http://example.test", "0.0.1"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/user-events", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type = %q, want text/event-stream", got)
	}
}
