package infrastructure

import (
	"context"

	"go.laravel.com/hash"

	"app/domain"
)

type PasswordHasher struct{}

func (PasswordHasher) Hash(ctx context.Context, password domain.Password) (string, error) {
	return hash.Make(ctx, password.Plain())
}
