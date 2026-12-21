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

type fakeCategorySaver struct {
	saved []domain.Category
	err   error
}

func (f *fakeCategorySaver) Save(_ context.Context, category domain.Category) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, category)

	return nil
}

func TestCreateCategory(t *testing.T) {
	errSave := errors.New("save failed")
	userID := uuid.NewV7()

	testCases := []struct {
		name      string
		input     usecase.CreateCategoryInput
		saveErr   error
		wantSaved []domain.Category
		wantErr   error
	}{
		{
			name:      "作成できる",
			input:     usecase.CreateCategoryInput{UserID: userID, Name: " Ｇｏ "},
			wantSaved: []domain.Category{{UserID: userID, Name: categoryName(t, "Go")}},
		},
		{
			name:    "名前が空",
			input:   usecase.CreateCategoryInput{UserID: userID, Name: ""},
			wantErr: domain.ErrCategoryNameRequired,
		},
		{
			name:    "名前が重複",
			input:   usecase.CreateCategoryInput{UserID: userID, Name: "Go"},
			saveErr: domain.ErrCategoryNameTaken,
			wantErr: domain.ErrCategoryNameTaken,
		},
		{
			name:    "保存に失敗",
			input:   usecase.CreateCategoryInput{UserID: userID, Name: "Go"},
			saveErr: errSave,
			wantErr: errSave,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeCategorySaver{err: tc.saveErr}
			createCategory := usecase.NewCreateCategory(repo)

			err := createCategory.Execute(t.Context(), tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(repo.saved, tc.wantSaved) {
				t.Errorf("saved = %+v, want %+v", repo.saved, tc.wantSaved)
			}
		})
	}
}
