package usecase

import (
	"context"
	"uuid"

	"app/domain"
)

type categoryUpdater interface {
	Update(ctx context.Context, category domain.Category) error
}

type UpdateCategoryInput struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

type UpdateCategory struct {
	finder  ownedCategoryFinder
	updater categoryUpdater
}

func NewUpdateCategory(finder ownedCategoryFinder, updater categoryUpdater) *UpdateCategory {
	return &UpdateCategory{finder: finder, updater: updater}
}

func (u *UpdateCategory) Execute(ctx context.Context, input UpdateCategoryInput) error {
	name, err := domain.NewCategoryName(input.Name)
	if err != nil {
		return err
	}

	category, err := u.finder.FindForUser(ctx, input.UserID, input.ID)
	if err != nil {
		return err
	}

	category.Name = name

	return u.updater.Update(ctx, category)
}
