package infrastructure

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/model"

	"app/domain/study"
	"app/models"
)

type CategoryRepository struct{}

func (CategoryRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]study.Category, error) {
	records, err := model.Query[models.Category]().Where("user_id", "=", userID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	categories := make([]study.Category, 0, len(records))
	for _, record := range records {
		categories = append(categories, study.Category{ID: record.ID, UserID: record.UserID, Name: record.Name})
	}

	return categories, nil
}
