package usecase_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeCategoryUpdater struct {
	updated []domain.Category
	err     error
}

func (f *fakeCategoryUpdater) Update(_ context.Context, category domain.Category) error {
	if f.err != nil {
		return f.err
	}
	f.updated = append(f.updated, category)

	return nil
}

func TestUpdateCategory(t *testing.T) {
	errFind := errors.New("find failed")
	errUpdate := errors.New("update failed")
	userID := uuid.NewV7()
	category := domain.Category{ID: uuid.NewV7(), UserID: userID, Name: domain.RestoreCategoryName("Go")}
	otherCategory := domain.Category{ID: uuid.NewV7(), UserID: uuid.NewV7(), Name: domain.RestoreCategoryName("数学")}
	categories := map[uuid.UUID]domain.Category{category.ID: category, otherCategory.ID: otherCategory}
	input := func(id uuid.UUID, name string) usecase.UpdateCategoryInput {
		return usecase.UpdateCategoryInput{ID: id, UserID: userID, Name: name}
	}

	testCases := []struct {
		name        string
		input       usecase.UpdateCategoryInput
		findErr     error
		updateErr   error
		wantUpdated []domain.Category
		wantErr     error
	}{
		{
			name:        "更新できる",
			input:       input(category.ID, "英語"),
			wantUpdated: []domain.Category{{ID: category.ID, UserID: userID, Name: categoryName(t, "英語")}},
		},
		{
			name:        "正規化して更新する",
			input:       input(category.ID, " ｶﾃｺﾞﾘ "),
			wantUpdated: []domain.Category{{ID: category.ID, UserID: userID, Name: categoryName(t, "カテゴリ")}},
		},
		{name: "名前が空", input: input(category.ID, ""), wantErr: domain.ErrCategoryNameRequired},
		{name: "名前が長すぎる", input: input(category.ID, strings.Repeat("あ", 51)), wantErr: domain.ErrCategoryNameTooLong},
		{name: "他のユーザーのカテゴリ", input: input(otherCategory.ID, "英語"), wantErr: domain.ErrCategoryNotFound},
		{name: "存在しないカテゴリ", input: input(uuid.NewV7(), "英語"), wantErr: domain.ErrCategoryNotFound},
		{name: "取得に失敗", input: input(category.ID, "英語"), findErr: errFind, wantErr: errFind},
		{name: "登録済みの名前", input: input(category.ID, "英語"), updateErr: domain.ErrCategoryNameTaken, wantErr: domain.ErrCategoryNameTaken},
		{name: "更新に失敗", input: input(category.ID, "英語"), updateErr: errUpdate, wantErr: errUpdate},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			updater := &fakeCategoryUpdater{err: tc.updateErr}
			updateCategory := usecase.NewUpdateCategory(&fakeOwnedCategoryFinder{categories: categories, err: tc.findErr}, updater)

			err := updateCategory.Execute(t.Context(), tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(updater.updated, tc.wantUpdated) {
				t.Errorf("updated = %+v, want %+v", updater.updated, tc.wantUpdated)
			}
		})
	}
}
