package infrastructure

import (
	"context"
	"time"

	"go.laravel.com/date"
)

type Clock struct{}

func (Clock) Now(ctx context.Context) time.Time {
	return date.Now(ctx)
}
