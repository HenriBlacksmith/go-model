package database

import (
	"testing"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
)

func TestUserEventFromPayload(t *testing.T) {
	tests := []struct {
		action string
		want   models.UserEventType
	}{
		{action: "INSERT", want: models.UserEventCreation},
		{action: "UPDATE", want: models.UserEventUpdate},
		{action: "DELETE", want: models.UserEventDeletion},
	}

	for _, test := range tests {
		t.Run(test.action, func(t *testing.T) {
			event, err := userEventFromPayload(`{"action":"` + test.action + `","data":{}}`)
			if err != nil {
				t.Fatalf("userEventFromPayload() error = %v", err)
			}
			if event.Type != test.want {
				t.Errorf("event type = %q, want %q", event.Type, test.want)
			}
		})
	}
}

func TestUserEventFromInvalidPayload(t *testing.T) {
	for _, payload := range []string{
		"not-json",
		`{"data":{}}`,
		`{"action":"TRUNCATE"}`,
	} {
		t.Run(payload, func(t *testing.T) {
			if _, err := userEventFromPayload(payload); err == nil {
				t.Error("userEventFromPayload() succeeded, want error")
			}
		})
	}
}
