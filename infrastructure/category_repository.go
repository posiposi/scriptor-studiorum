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
		categories = append(categories, toDomainCategory(record))
	}

	return categories, nil
}

func (CategoryRepository) ExistsForUser(ctx context.Context, userID, categoryID uuid.UUID) (bool, error) {
	exists, err := model.Query[models.Category]().Where("id", "=", categoryID).Where("user_id", "=", userID).Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check category: %w", err)
	}

	return exists, nil
}

func (CategoryRepository) FindForUser(ctx context.Context, userID, id uuid.UUID) (domain.Category, error) {
	record, err := model.Query[models.Category]().Where("id", "=", id).Where("user_id", "=", userID).First(ctx)
	if db.IsNotFound(err) {
		return domain.Category{}, domain.ErrCategoryNotFound
	}
	if err != nil {
		return domain.Category{}, fmt.Errorf("find category: %w", err)
	}

	return toDomainCategory(record), nil
}

func (CategoryRepository) Update(ctx context.Context, category domain.Category) error {
	_, err := model.Query[models.Category]().
		Where("id", "=", category.ID).
		Where("user_id", "=", category.UserID).
		Update(ctx, db.Values{"name": category.Name.String()})
	if db.IsUniqueViolation(err) {
		return domain.ErrCategoryNameTaken
	}
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}

	return nil
}

func (CategoryRepository) DeleteForUser(ctx context.Context, userID, id uuid.UUID) error {
	deleted, err := model.Query[models.Category]().Where("id", "=", id).Where("user_id", "=", userID).Delete(ctx)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return domain.ErrCategoryInUse
	}
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if deleted == 0 {
		return domain.ErrCategoryNotFound
	}

	return nil
}

func toDomainCategory(record models.Category) domain.Category {
	return domain.Category{
		ID:     record.ID,
		UserID: record.UserID,
		Name:   domain.RestoreCategoryName(record.Name),
	}
}
