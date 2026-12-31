package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/infrastructure"
	"app/usecase"
)

type Services struct {
	CreateUser         *usecase.CreateUser
	CreateCategory     *usecase.CreateCategory
	ListCategories     *usecase.ListCategories
	GetCategory        *usecase.GetCategory
	UpdateCategory     *usecase.UpdateCategory
	DeleteCategory     *usecase.DeleteCategory
	ListStudyRecords   *usecase.ListStudyRecords
	CreateStudyRecord  *usecase.CreateStudyRecord
	GetStudyRecord     *usecase.GetStudyRecord
	UpdateStudyRecord  *usecase.UpdateStudyRecord
	DeleteStudyRecord  *usecase.DeleteStudyRecord
	SummarizeStudyTime *usecase.SummarizeStudyTime
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		CreateUser:     usecase.NewCreateUser(infrastructure.PasswordHasher{}, infrastructure.UserRepository{}),
		CreateCategory: usecase.NewCreateCategory(infrastructure.CategoryRepository{}),
		ListCategories: usecase.NewListCategories(infrastructure.CategoryRepository{}),
		GetCategory:    usecase.NewGetCategory(infrastructure.CategoryRepository{}),
		UpdateCategory: usecase.NewUpdateCategory(infrastructure.CategoryRepository{}, infrastructure.CategoryRepository{}),
		DeleteCategory: usecase.NewDeleteCategory(infrastructure.CategoryRepository{}),
		ListStudyRecords: usecase.NewListStudyRecords(
			infrastructure.StudyRecordRepository{},
			infrastructure.CategoryRepository{},
		),
		CreateStudyRecord: usecase.NewCreateStudyRecord(
			infrastructure.StudyRecordRepository{},
			infrastructure.CategoryRepository{},
			infrastructure.Clock{},
		),
		GetStudyRecord: usecase.NewGetStudyRecord(infrastructure.StudyRecordRepository{}),
		UpdateStudyRecord: usecase.NewUpdateStudyRecord(
			infrastructure.StudyRecordRepository{},
			infrastructure.StudyRecordRepository{},
			infrastructure.CategoryRepository{},
			infrastructure.Clock{},
		),
		DeleteStudyRecord:  usecase.NewDeleteStudyRecord(infrastructure.StudyRecordRepository{}),
		SummarizeStudyTime: usecase.NewSummarizeStudyTime(infrastructure.StudyTimeQuery{}, infrastructure.Clock{}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
