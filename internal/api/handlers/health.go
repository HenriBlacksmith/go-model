package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/HenriBlacksmith/go-model/internal/api/models"
)

// HealthHandler responds with a simple liveness payload.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.HealthResponse{Status: "ok"})
}
