package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
	"github.com/jackc/pgx/v5"
)

const userEventsChannel = "user_events"

func (r *UserRepository) SubscribeUserEvents(ctx context.Context) (<-chan models.UserEvent, error) {
	conn, err := pgx.Connect(ctx, r.dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL for user events: %w", err)
	}
	if _, err := conn.Exec(ctx, "LISTEN "+userEventsChannel); err != nil {
		_ = conn.Close(context.Background())

		return nil, fmt.Errorf("listen for user events: %w", err)
	}

	events := make(chan models.UserEvent, 16)
	go func() {
		defer close(events)
		defer func() {
			if err := conn.Close(context.Background()); err != nil {
				slog.Error("close PostgreSQL user event connection", slog.String("error", err.Error()))
			}
		}()

		for {
			notification, err := conn.WaitForNotification(ctx)
			if err != nil {
				if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					slog.Error("wait for PostgreSQL user event", slog.String("error", err.Error()))
				}

				return
			}

			event, err := userEventFromPayload(notification.Payload)
			if err != nil {
				slog.Warn("dropping malformed PostgreSQL user event", slog.String("error", err.Error()))

				continue
			}
			select {
			case events <- event:
			case <-ctx.Done():
				return
			}
		}
	}()

	return events, nil
}

func userEventFromPayload(payload string) (models.UserEvent, error) {
	var notification struct {
		Action string `json:"action"`
	}
	if err := json.Unmarshal([]byte(payload), &notification); err != nil {
		return models.UserEvent{}, fmt.Errorf("decode notification: %w", err)
	}

	switch notification.Action {
	case "INSERT":
		return models.UserEvent{Type: models.UserEventCreation}, nil
	case "UPDATE":
		return models.UserEvent{Type: models.UserEventUpdate}, nil
	case "DELETE":
		return models.UserEvent{Type: models.UserEventDeletion}, nil
	default:
		return models.UserEvent{}, fmt.Errorf("unknown database action %q", notification.Action)
	}
}
