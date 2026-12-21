package usecase

import (
	"context"
	"uuid"

	"app/domain/study"
)

type categoryLister interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]study.Category, error)
}

type ListCategories struct {
	categories categoryLister
}

func NewListCategories(categories categoryLister) *ListCategories {
	return &ListCategories{categories: categories}
}

func (l *ListCategories) Execute(ctx context.Context, userID uuid.UUID) ([]study.Category, error) {
	return l.categories.ListByUser(ctx, userID)
}
