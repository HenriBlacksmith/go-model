package models

type HealthStatus string

const (
	HealthPass HealthStatus = "pass"
	HealthFail HealthStatus = "fail"
)

type HealthCheck struct {
	ComponentType string       `json:"componentType"`
	Status        HealthStatus `json:"status"`
}

type HealthResponse struct {
	Status    HealthStatus           `json:"status"`
	Version   string                 `json:"version"`
	ReleaseID string                 `json:"releaseId"`
	Checks    map[string]HealthCheck `json:"checks,omitempty"`
	Notes     []string               `json:"notes,omitempty"`
}
