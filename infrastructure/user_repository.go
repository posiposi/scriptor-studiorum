package infrastructure

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/domain/account"
	"app/models"
)

type UserRepository struct{}

func (UserRepository) Save(ctx context.Context, user account.User) error {
	record := models.User{
		Name:     user.Name.String(),
		Email:    user.Email.String(),
		Password: user.PasswordHash,
	}

	err := model.Create(ctx, &record)
	if db.IsUniqueViolation(err) {
		return account.ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("save user: %w", err)
	}

	return nil
}
