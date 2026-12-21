package usecase_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeCategories struct {
	categories []domain.Category
	err        error
	gotUserID  uuid.UUID
}

func (f *fakeCategories) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Category, error) {
	f.gotUserID = userID
	if f.err != nil {
		return nil, f.err
	}

	return f.categories, nil
}

func TestListCategories(t *testing.T) {
	errList := errors.New("list failed")
	userID := uuid.NewV7()
	categories := []domain.Category{
		{ID: uuid.NewV7(), UserID: userID, Name: categoryName(t, "Go")},
		{ID: uuid.NewV7(), UserID: userID, Name: categoryName(t, "英語")},
	}

	testCases := []struct {
		name    string
		stored  []domain.Category
		listErr error
		want    []domain.Category
		wantErr error
	}{
		{name: "カテゴリを返す", stored: categories, want: categories},
		{name: "カテゴリがない", stored: nil, want: nil},
		{name: "取得に失敗", listErr: errList, wantErr: errList},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeCategories{categories: tc.stored, err: tc.listErr}
			listCategories := usecase.NewListCategories(repo)

			got, err := listCategories.Execute(t.Context(), userID)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if repo.gotUserID != userID {
				t.Errorf("ListByUser() userID = %v, want %v", repo.gotUserID, userID)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Execute() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func categoryName(t *testing.T, s string) domain.CategoryName {
	t.Helper()
	name, err := domain.NewCategoryName(s)
	if err != nil {
		t.Fatal(err)
	}

	return name
}
