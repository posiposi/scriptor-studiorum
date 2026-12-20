package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/infrastructure"
	"app/usecase"
)

type Services struct {
	CreateUser *usecase.CreateUser
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		CreateUser: usecase.NewCreateUser(infrastructure.PasswordHasher{}, infrastructure.UserRepository{}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
