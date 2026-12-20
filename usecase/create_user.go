package usecase

import (
	"context"
	"fmt"

	"app/domain/account"
)

type passwordHasher interface {
	Hash(ctx context.Context, password account.Password) (string, error)
}

type userSaver interface {
	Save(ctx context.Context, user account.User) error
}

type CreateUser struct {
	hasher passwordHasher
	users  userSaver
}

type CreateUserInput struct {
	Name     string
	Email    string
	Password string
}

func NewCreateUser(hasher passwordHasher, users userSaver) *CreateUser {
	return &CreateUser{hasher: hasher, users: users}
}

func (c *CreateUser) Execute(ctx context.Context, input CreateUserInput) error {
	name, err := account.NewName(input.Name)
	if err != nil {
		return err
	}
	email, err := account.NewEmail(input.Email)
	if err != nil {
		return err
	}
	password, err := account.NewPassword(input.Password)
	if err != nil {
		return err
	}

	hash, err := c.hasher.Hash(ctx, password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return c.users.Save(ctx, account.User{Name: name, Email: email, PasswordHash: hash})
}
