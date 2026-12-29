package domain

import (
	"slices"
	"uuid"
)

type Categories []Category

func (c Categories) Contains(id uuid.UUID) bool {
	return slices.ContainsFunc(c, func(category Category) bool {
		return category.ID == id
	})
}
