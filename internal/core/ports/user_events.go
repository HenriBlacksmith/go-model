package ports

import (
	"context"

	"github.com/HenriBlacksmith/go-model/internal/core/models"
)

type UserEventSource interface {
	SubscribeUserEvents(ctx context.Context) (<-chan models.UserEvent, error)
}
