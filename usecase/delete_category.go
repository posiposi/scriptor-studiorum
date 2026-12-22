package usecase

import (
	"context"
	"uuid"
)

type ownedCategoryDeleter interface {
	DeleteForUser(ctx context.Context, userID, id uuid.UUID) error
}

type DeleteCategory struct {
	categories ownedCategoryDeleter
}

func NewDeleteCategory(categories ownedCategoryDeleter) *DeleteCategory {
	return &DeleteCategory{categories: categories}
}

func (d *DeleteCategory) Execute(ctx context.Context, userID, id uuid.UUID) error {
	return d.categories.DeleteForUser(ctx, userID, id)
}
