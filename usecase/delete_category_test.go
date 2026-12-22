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

type fakeOwnedCategoryDeleter struct {
	owners  map[uuid.UUID]uuid.UUID
	inUse   map[uuid.UUID]bool
	err     error
	deleted []uuid.UUID
}

func (f *fakeOwnedCategoryDeleter) DeleteForUser(_ context.Context, userID, id uuid.UUID) error {
	if f.err != nil {
		return f.err
	}
	owner, ok := f.owners[id]
	if !ok || owner != userID {
		return domain.ErrCategoryNotFound
	}
	if f.inUse[id] {
		return domain.ErrCategoryInUse
	}
	f.deleted = append(f.deleted, id)

	return nil
}

func TestDeleteCategory(t *testing.T) {
	errDelete := errors.New("delete failed")
	userID := uuid.NewV7()
	categoryID := uuid.NewV7()
	usedCategoryID := uuid.NewV7()
	otherCategoryID := uuid.NewV7()
	owners := map[uuid.UUID]uuid.UUID{categoryID: userID, usedCategoryID: userID, otherCategoryID: uuid.NewV7()}
	inUse := map[uuid.UUID]bool{usedCategoryID: true}

	testCases := []struct {
		name        string
		id          uuid.UUID
		deleteErr   error
		wantDeleted []uuid.UUID
		wantErr     error
	}{
		{name: "自分のカテゴリを削除できる", id: categoryID, wantDeleted: []uuid.UUID{categoryID}},
		{name: "学習記録で使用中のカテゴリ", id: usedCategoryID, wantErr: domain.ErrCategoryInUse},
		{name: "他のユーザーのカテゴリ", id: otherCategoryID, wantErr: domain.ErrCategoryNotFound},
		{name: "存在しないカテゴリ", id: uuid.NewV7(), wantErr: domain.ErrCategoryNotFound},
		{name: "削除に失敗", id: categoryID, deleteErr: errDelete, wantErr: errDelete},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			deleter := &fakeOwnedCategoryDeleter{owners: owners, inUse: inUse, err: tc.deleteErr}
			deleteCategory := usecase.NewDeleteCategory(deleter)

			err := deleteCategory.Execute(t.Context(), userID, tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(deleter.deleted, tc.wantDeleted) {
				t.Errorf("deleted = %v, want %v", deleter.deleted, tc.wantDeleted)
			}
		})
	}
}
