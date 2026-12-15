package ports

import "context"

type HealthChecker interface {
	CheckHealth(ctx context.Context) error
}
