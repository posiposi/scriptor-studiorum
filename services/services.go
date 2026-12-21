package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/infrastructure"
	"app/usecase"
)

type Services struct {
	CreateUser     *usecase.CreateUser
	ListCategories *usecase.ListCategories
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		CreateUser:     usecase.NewCreateUser(infrastructure.PasswordHasher{}, infrastructure.UserRepository{}),
		ListCategories: usecase.NewListCategories(infrastructure.CategoryRepository{}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
