package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/infrastructure"
	"app/usecase"
)

type Services struct {
	CreateUser        *usecase.CreateUser
	CreateCategory    *usecase.CreateCategory
	ListCategories    *usecase.ListCategories
	ListStudyRecords  *usecase.ListStudyRecords
	CreateStudyRecord *usecase.CreateStudyRecord
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		CreateUser:     usecase.NewCreateUser(infrastructure.PasswordHasher{}, infrastructure.UserRepository{}),
		CreateCategory: usecase.NewCreateCategory(infrastructure.CategoryRepository{}),
		ListCategories: usecase.NewListCategories(infrastructure.CategoryRepository{}),
		ListStudyRecords: usecase.NewListStudyRecords(
			infrastructure.StudyRecordRepository{},
			infrastructure.CategoryRepository{},
		),
		CreateStudyRecord: usecase.NewCreateStudyRecord(
			infrastructure.StudyRecordRepository{},
			infrastructure.CategoryRepository{},
			infrastructure.Clock{},
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
