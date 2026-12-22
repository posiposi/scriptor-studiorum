package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeOwnedStudyRecordFinder struct {
	records map[uuid.UUID]domain.StudyRecord
	err     error
}

func (f *fakeOwnedStudyRecordFinder) FindForUser(_ context.Context, userID, id uuid.UUID) (domain.StudyRecord, error) {
	if f.err != nil {
		return domain.StudyRecord{}, f.err
	}
	record, ok := f.records[id]
	if !ok || record.UserID != userID {
		return domain.StudyRecord{}, domain.ErrStudyRecordNotFound
	}

	return record, nil
}

func TestGetStudyRecord(t *testing.T) {
	errFind := errors.New("find failed")
	userID := uuid.NewV7()
	otherUserID := uuid.NewV7()
	record := domain.StudyRecord{
		ID:         uuid.NewV7(),
		UserID:     userID,
		CategoryID: uuid.NewV7(),
		Name:       domain.RestoreStudyRecordName("A Tour of Go"),
		StudiedOn:  domain.RestoreStudyDate(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)),
		Duration:   domain.RestoreStudyDuration(90),
		Memo:       domain.RestoreStudyMemo("並行処理まで"),
	}
	otherRecord := domain.StudyRecord{ID: uuid.NewV7(), UserID: otherUserID}
	records := map[uuid.UUID]domain.StudyRecord{record.ID: record, otherRecord.ID: otherRecord}

	testCases := []struct {
		name    string
		id      uuid.UUID
		findErr error
		want    domain.StudyRecord
		wantErr error
	}{
		{name: "自分の学習記録を取得できる", id: record.ID, want: record},
		{name: "他のユーザーの学習記録", id: otherRecord.ID, wantErr: domain.ErrStudyRecordNotFound},
		{name: "存在しない学習記録", id: uuid.NewV7(), wantErr: domain.ErrStudyRecordNotFound},
		{name: "取得に失敗", id: record.ID, findErr: errFind, wantErr: errFind},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			getStudyRecord := usecase.NewGetStudyRecord(&fakeOwnedStudyRecordFinder{records: records, err: tc.findErr})

			got, err := getStudyRecord.Execute(t.Context(), userID, tc.id)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Execute() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
