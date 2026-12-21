package usecase

import (
	"context"
	"uuid"

	"app/domain"
)

type categorySaver interface {
	Save(ctx context.Context, category domain.Category) error
}

type CreateCategory struct {
	categories categorySaver
}

type CreateCategoryInput struct {
	UserID uuid.UUID
	Name   string
}

func NewCreateCategory(categories categorySaver) *CreateCategory {
	return &CreateCategory{categories: categories}
}

func (c *CreateCategory) Execute(ctx context.Context, input CreateCategoryInput) error {
	name, err := domain.NewCategoryName(input.Name)
	if err != nil {
		return err
	}

	return c.categories.Save(ctx, domain.Category{UserID: input.UserID, Name: name})
}
