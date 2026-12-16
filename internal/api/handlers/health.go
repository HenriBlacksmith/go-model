package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

const apiVersion = "v1"

type HealthHandler struct {
	checker   ports.HealthChecker
	releaseID string
}

func NewHealthHandler(checker ports.HealthChecker, releaseID string) *HealthHandler {
	return &HealthHandler{checker: checker, releaseID: releaseID}
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	checkType := r.URL.Query().Get("check_type")
	if checkType == "" {
		checkType = "liveness"
	}
	if checkType != "liveness" && checkType != "readiness" {
		writeValidationProblem(w, r, "#/check_type", "check_type must be either liveness or readiness.")

		return
	}

	response := models.HealthResponse{
		Status:    models.HealthPass,
		Version:   apiVersion,
		ReleaseID: h.releaseID,
	}
	statusCode := http.StatusOK
	if checkType == "readiness" {
		checkStatus := models.HealthPass
		if err := h.checker.CheckHealth(r.Context()); err != nil {
			checkStatus = models.HealthFail
			statusCode = http.StatusServiceUnavailable
		}
		response.Status = checkStatus
		response.Checks = map[string]models.HealthCheck{
			"datastore:health": {
				ComponentType: "datastore",
				Status:        checkStatus,
			},
		}
	}

	w.Header().Set("Content-Type", "application/health+json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write health response: %v", err)
	}
}
