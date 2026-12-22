package usecase_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeOwnedCategoryFinder struct {
	categories map[uuid.UUID]domain.Category
	err        error
}

func (f *fakeOwnedCategoryFinder) FindForUser(_ context.Context, userID, id uuid.UUID) (domain.Category, error) {
	if f.err != nil {
		return domain.Category{}, f.err
	}
	category, ok := f.categories[id]
	if !ok || category.UserID != userID {
		return domain.Category{}, domain.ErrCategoryNotFound
	}

	return category, nil
}

func TestGetCategory(t *testing.T) {
	errFind := errors.New("find failed")
	userID := uuid.NewV7()
	category := domain.Category{ID: uuid.NewV7(), UserID: userID, Name: domain.RestoreCategoryName("Go")}
	otherCategory := domain.Category{ID: uuid.NewV7(), UserID: uuid.NewV7(), Name: domain.RestoreCategoryName("数学")}
	categories := map[uuid.UUID]domain.Category{category.ID: category, otherCategory.ID: otherCategory}

	testCases := []struct {
		name    string
		id      uuid.UUID
		findErr error
		want    domain.Category
		wantErr error
	}{
		{name: "自分のカテゴリを取得できる", id: category.ID, want: category},
		{name: "他のユーザーのカテゴリ", id: otherCategory.ID, wantErr: domain.ErrCategoryNotFound},
		{name: "存在しないカテゴリ", id: uuid.NewV7(), wantErr: domain.ErrCategoryNotFound},
		{name: "取得に失敗", id: category.ID, findErr: errFind, wantErr: errFind},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			getCategory := usecase.NewGetCategory(&fakeOwnedCategoryFinder{categories: categories, err: tc.findErr})

			got, err := getCategory.Execute(t.Context(), userID, tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Execute() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
