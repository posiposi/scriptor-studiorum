package usecase

import (
	"context"
	"fmt"

	"app/domain"
)

type passwordHasher interface {
	Hash(ctx context.Context, password domain.Password) (string, error)
}

type userSaver interface {
	Save(ctx context.Context, user domain.User) error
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
	name, err := domain.NewUserName(input.Name)
	if err != nil {
		return err
	}
	email, err := domain.NewEmail(input.Email)
	if err != nil {
		return err
	}
	password, err := domain.NewPassword(input.Password)
	if err != nil {
		return err
	}

	hash, err := c.hasher.Hash(ctx, password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	return c.users.Save(ctx, domain.User{Name: name, Email: email, PasswordHash: hash})
}
