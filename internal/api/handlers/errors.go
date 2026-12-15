package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeProblem(w, r, http.StatusNotFound, "Not Found", "")
}

func MethodNotAllowedHandler(allowedMethods string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allowedMethods)
		writeProblem(w, r, http.StatusMethodNotAllowed, "Method Not Allowed", "")
	}
}

func writeValidationProblem(w http.ResponseWriter, r *http.Request, pointer, detail string) {
	writeProblemResponse(w, r, models.ProblemResponse{
		Type:     "about:blank",
		Title:    "The request was invalid.",
		Status:   http.StatusBadRequest,
		Instance: r.URL.Path,
		Errors: []models.ValidationError{
			{Detail: detail, Pointer: pointer},
		},
	})
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, title, detail string) {
	writeProblemResponse(w, r, models.ProblemResponse{
		Type:     "about:blank",
		Title:    title,
		Detail:   detail,
		Status:   status,
		Instance: r.URL.Path,
	})
}

func writeProblemResponse(w http.ResponseWriter, r *http.Request, response models.ProblemResponse) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(response.Status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write API problem response: %v", err)
	}
}
