package usecase

import (
	"context"
	"uuid"

	"app/domain"
)

type ownedCategoryFinder interface {
	FindForUser(ctx context.Context, userID, id uuid.UUID) (domain.Category, error)
}

type GetCategory struct {
	categories ownedCategoryFinder
}

func NewGetCategory(categories ownedCategoryFinder) *GetCategory {
	return &GetCategory{categories: categories}
}

func (g *GetCategory) Execute(ctx context.Context, userID, id uuid.UUID) (domain.Category, error) {
	return g.categories.FindForUser(ctx, userID, id)
}
