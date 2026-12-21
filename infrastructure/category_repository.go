package infrastructure

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/domain"
	"app/models"
)

type CategoryRepository struct{}

func (CategoryRepository) Save(ctx context.Context, category domain.Category) error {
	record := models.Category{UserID: category.UserID, Name: category.Name.String()}

	err := model.Create(ctx, &record)
	if db.IsUniqueViolation(err) {
		return domain.ErrCategoryNameTaken
	}
	if err != nil {
		return fmt.Errorf("save category: %w", err)
	}

	return nil
}

func (CategoryRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.Category, error) {
	records, err := model.Query[models.Category]().Where("user_id", "=", userID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	categories := make([]domain.Category, 0, len(records))
	for _, record := range records {
		name, err := domain.NewCategoryName(record.Name)
		if err != nil {
			return nil, fmt.Errorf("restore category %s: %w", record.ID, err)
		}
		categories = append(categories, domain.Category{ID: record.ID, UserID: record.UserID, Name: name})
	}

	return categories, nil
}
