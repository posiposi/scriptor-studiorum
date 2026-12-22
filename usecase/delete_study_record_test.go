package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeOwnedStudyRecordDeleter struct {
	owners  map[uuid.UUID]uuid.UUID
	err     error
	deleted []uuid.UUID
}

func (f *fakeOwnedStudyRecordDeleter) DeleteForUser(_ context.Context, userID, id uuid.UUID) error {
	if f.err != nil {
		return f.err
	}
	owner, ok := f.owners[id]
	if !ok || owner != userID {
		return domain.ErrStudyRecordNotFound
	}
	f.deleted = append(f.deleted, id)

	return nil
}

func TestDeleteStudyRecord(t *testing.T) {
	errDelete := errors.New("delete failed")
	userID := uuid.NewV7()
	recordID := uuid.NewV7()
	otherRecordID := uuid.NewV7()
	owners := map[uuid.UUID]uuid.UUID{recordID: userID, otherRecordID: uuid.NewV7()}

	testCases := []struct {
		name        string
		id          uuid.UUID
		deleteErr   error
		wantDeleted []uuid.UUID
		wantErr     error
	}{
		{name: "自分の学習記録を削除できる", id: recordID, wantDeleted: []uuid.UUID{recordID}},
		{name: "他のユーザーの学習記録", id: otherRecordID, wantErr: domain.ErrStudyRecordNotFound},
		{name: "存在しない学習記録", id: uuid.NewV7(), wantErr: domain.ErrStudyRecordNotFound},
		{name: "削除に失敗", id: recordID, deleteErr: errDelete, wantErr: errDelete},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			deleter := &fakeOwnedStudyRecordDeleter{owners: owners, err: tc.deleteErr}
			deleteStudyRecord := usecase.NewDeleteStudyRecord(deleter)

			err := deleteStudyRecord.Execute(t.Context(), userID, tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(deleter.deleted, tc.wantDeleted) {
				t.Errorf("deleted = %v, want %v", deleter.deleted, tc.wantDeleted)
			}
		})
	}
}
