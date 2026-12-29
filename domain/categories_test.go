package domain_test

import (
	"testing"
	"uuid"

	"app/domain"
)

func TestCategoriesContains(t *testing.T) {
	go1 := domain.Category{ID: uuid.NewV7(), Name: domain.RestoreCategoryName("Go")}
	english := domain.Category{ID: uuid.NewV7(), Name: domain.RestoreCategoryName("英語")}

	testCases := []struct {
		name       string
		categories domain.Categories
		id         uuid.UUID
		want       bool
	}{
		{name: "含まれる", categories: domain.Categories{go1, english}, id: english.ID, want: true},
		{name: "含まれない", categories: domain.Categories{go1, english}, id: uuid.NewV7(), want: false},
		{name: "空", categories: domain.Categories{}, id: go1.ID, want: false},
		{name: "nil", categories: nil, id: go1.ID, want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.categories.Contains(tc.id); got != tc.want {
				t.Errorf("Contains(%v) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}
