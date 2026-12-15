package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/HenriBlacksmith/go-model/internal/core/ports"
)

type UserEventsHandler struct {
	source ports.UserEventSource
}

func NewUserEventsHandler(source ports.UserEventSource) *UserEventsHandler {
	return &UserEventsHandler{source: source}
}

func (h *UserEventsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeProblem(w, r, http.StatusInternalServerError, "An unexpected error occurred.", "")
		return
	}

	events, err := h.source.SubscribeUserEvents(r.Context())
	if err != nil {
		log.Printf("subscribe to user events: %v", err)
		writeProblem(w, r, http.StatusInternalServerError, "An unexpected error occurred.", "")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case event, open := <-events:
			if !open {
				return
			}
			eventType := string(event.Type)
			if _, err := fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", uuid.New(), eventType, eventType); err != nil {
				log.Printf("write user event: %v", err)
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				log.Printf("write user event heartbeat: %v", err)
				return
			}
			flusher.Flush()
		}
	}
}
