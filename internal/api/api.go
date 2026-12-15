// Package api wires the HTTP routes of go-model, mirroring the python-model FastAPI app.
package api

import "net/http"

// New returns the root http.Handler with all routes mounted.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	return mux
}
