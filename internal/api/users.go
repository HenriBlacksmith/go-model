package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
	"github.com/HenriBlacksmith/go-model/internal/core/users"
)

const (
	defaultPageSize = 10
	maxPageSize     = 100
	maxRequestSize  = 1 << 20
)

var usernamePattern = regexp.MustCompile(`^[a-z][a-z_]*[a-z]$`)

type userService interface {
	Create(ctx context.Context, username string) (models.User, error)
	Get(ctx context.Context, id uuid.UUID) (models.User, error)
	List(ctx context.Context, page, pageSize int) ([]models.User, int64, error)
	Update(ctx context.Context, id uuid.UUID, username string) (models.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type userHandler struct {
	users   userService
	baseURL string
}

type userRequest struct {
	Username string `json:"username"`
}

type userResponse struct {
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type paginationLinks struct {
	Self  string  `json:"self"`
	First string  `json:"first"`
	Last  string  `json:"last"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
}

type paginatedResponse struct {
	PageSize int             `json:"page_size"`
	Page     int             `json:"page"`
	Total    int64           `json:"total"`
	Data     []userResponse  `json:"data"`
	Links    paginationLinks `json:"links"`
}

type problemResponse struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Detail   string `json:"detail,omitempty"`
	Status   int    `json:"status"`
	Instance string `json:"instance,omitempty"`
}

func (h userHandler) createUser(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}
	user, err := h.users.Create(r.Context(), request.Username)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (h userHandler) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(w, r)
	if !ok {
		return
	}
	user, err := h.users.Get(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	response := toUserResponse(user)
	writeConditionalJSON(w, r, http.StatusOK, response)
}

func (h userHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	page, err := parsePositiveQuery(r, "page", 0)
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", err.Error())
		return
	}
	pageSize, err := parsePositiveQuery(r, "page_size", defaultPageSize)
	if err != nil || pageSize > maxPageSize {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", fmt.Sprintf("page_size must be between 1 and %d.", maxPageSize))
		return
	}
	maxInt := int(^uint(0) >> 1)
	if page == maxInt || page > maxInt/pageSize {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", "page is too large.")
		return
	}

	users, total, err := h.users.List(r.Context(), page, pageSize)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	data := make([]userResponse, len(users))
	for i, user := range users {
		data[i] = toUserResponse(user)
	}
	response := paginatedResponse{
		PageSize: pageSize,
		Page:     page,
		Total:    total,
		Data:     data,
		Links:    h.buildPaginationLinks(r, page, pageSize, total),
	}
	writeConditionalJSON(w, r, http.StatusOK, response)
}

func (h userHandler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(w, r)
	if !ok {
		return
	}
	request, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}
	user, err := h.users.Update(r.Context(), id, request.Username)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h userHandler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseUserID(w, r)
	if !ok {
		return
	}
	if err := h.users.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h userHandler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, users.ErrUserNotFound):
		writeProblem(w, r, http.StatusNotFound, "Not Found", err.Error())
	case errors.Is(err, users.ErrUsernameAlreadyInUse):
		writeProblem(w, r, http.StatusConflict, "Conflict", err.Error())
	default:
		log.Printf("user API operation failed: %v", err)
		writeProblem(w, r, http.StatusInternalServerError, "An unexpected error occurred.", "")
	}
}

func decodeUserRequest(w http.ResponseWriter, r *http.Request) (userRequest, bool) {
	var request userRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", "A valid JSON object is required.")
		return userRequest{}, false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", "The request must contain a single JSON object.")
		return userRequest{}, false
	}
	if len(request.Username) < 2 || len(request.Username) > 100 || !usernamePattern.MatchString(request.Username) {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", "username must be 2 to 100 lowercase letters or underscores, and start and end with a letter.")
		return userRequest{}, false
	}
	return request, true
}

func parseUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeProblem(w, r, http.StatusBadRequest, "The request was invalid.", "id must be a valid UUID.")
		return uuid.Nil(), false
	}
	return id, true
}

func parsePositiveQuery(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		if fallback > 0 {
			return fallback, nil
		}
		return 0, fmt.Errorf("%s is required and must be a positive integer.", key)
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer.", key)
	}
	return parsed, nil
}

func (h userHandler) buildPaginationLinks(r *http.Request, page, pageSize int, total int64) paginationLinks {
	lastPage := int64(1)
	if total > 0 {
		lastPage = (total-1)/int64(pageSize) + 1
	}
	baseURL := h.baseURL
	if baseURL == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		baseURL = scheme + "://" + r.Host
	}
	makeLink := func(page int64) string {
		return fmt.Sprintf("%s/api/v1/users?page=%d&page_size=%d", baseURL, page, pageSize)
	}
	links := paginationLinks{
		Self:  makeLink(int64(page)),
		First: makeLink(1),
		Last:  makeLink(lastPage),
	}
	if page > 1 {
		link := makeLink(int64(page - 1))
		links.Prev = &link
	}
	if int64(page) < lastPage {
		link := makeLink(int64(page + 1))
		links.Next = &link
	}
	return links
}

func writeConditionalJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		log.Printf("encode API response: %v", err)
		writeProblem(w, r, http.StatusInternalServerError, "An unexpected error occurred.", "")
		return
	}
	hash := sha256.Sum256(body)
	tag := `"` + hex.EncodeToString(hash[:]) + `"`
	w.Header().Set("ETag", tag)
	if ifNoneMatchMatches(r.Header.Get("If-None-Match"), tag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("write API response: %v", err)
	}
}

func ifNoneMatchMatches(header, tag string) bool {
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" {
			return true
		}
		if strings.TrimPrefix(candidate, "W/") == tag {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON API response: %v", err)
	}
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(problemResponse{
		Type:     "about:blank",
		Title:    title,
		Detail:   detail,
		Status:   status,
		Instance: r.URL.Path,
	}); err != nil {
		log.Printf("write API problem response: %v", err)
	}
}

func toUserResponse(user models.User) userResponse {
	return userResponse{
		UserID:    user.ID,
		Username:  user.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
