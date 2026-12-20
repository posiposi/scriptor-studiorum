package infrastructure

import (
	"context"

	"go.laravel.com/hash"

	"app/domain/account"
)

type PasswordHasher struct{}

func (PasswordHasher) Hash(ctx context.Context, password account.Password) (string, error) {
	return hash.Make(ctx, password.Plain())
}
