package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	"app/domain"
	"app/usecase"
)

type fakeStudyRecordUpdater struct {
	updated []domain.StudyRecord
	err     error
}

func (f *fakeStudyRecordUpdater) Update(_ context.Context, record domain.StudyRecord) error {
	if f.err != nil {
		return f.err
	}
	f.updated = append(f.updated, record)

	return nil
}

func TestUpdateStudyRecord(t *testing.T) {
	errFind := errors.New("find failed")
	errList := errors.New("list failed")
	errUpdate := errors.New("update failed")
	userID := uuid.NewV7()
	otherUserID := uuid.NewV7()
	categoryID := uuid.NewV7()
	newCategoryID := uuid.NewV7()
	otherCategoryID := uuid.NewV7()
	owned := domain.Categories{{ID: categoryID, UserID: userID}, {ID: newCategoryID, UserID: userID}}
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	today := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	record := domain.StudyRecord{
		ID:         uuid.NewV7(),
		UserID:     userID,
		CategoryID: categoryID,
		Name:       domain.RestoreStudyRecordName("A Tour of Go"),
		StudiedOn:  domain.RestoreStudyDate(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)),
		Duration:   domain.RestoreStudyDuration(30),
		Memo:       domain.RestoreStudyMemo("基本まで"),
	}
	otherRecord := domain.StudyRecord{ID: uuid.NewV7(), UserID: otherUserID, CategoryID: otherCategoryID}
	records := map[uuid.UUID]domain.StudyRecord{record.ID: record, otherRecord.ID: otherRecord}
	valid := usecase.UpdateStudyRecordInput{
		ID:              record.ID,
		UserID:          userID,
		CategoryID:      newCategoryID,
		Name:            " Effective Go ",
		StudiedOn:       today,
		DurationMinutes: 90,
		Memo:            " 並行処理まで ",
	}
	with := func(change func(*usecase.UpdateStudyRecordInput)) usecase.UpdateStudyRecordInput {
		input := valid
		change(&input)
		return input
	}

	testCases := []struct {
		name        string
		input       usecase.UpdateStudyRecordInput
		findErr     error
		listErr     error
		updateErr   error
		wantUpdated []domain.StudyRecord
		wantErr     error
	}{
		{
			name:  "更新できる",
			input: valid,
			wantUpdated: []domain.StudyRecord{{
				ID:         record.ID,
				UserID:     userID,
				CategoryID: newCategoryID,
				Name:       studyRecordName(t, "Effective Go"),
				StudiedOn:  studyDate(t, today, now),
				Duration:   studyDuration(t, 90),
				Memo:       studyMemo(t, "並行処理まで"),
			}},
		},
		{
			name:  "メモを空にする",
			input: with(func(i *usecase.UpdateStudyRecordInput) { i.Memo = "" }),
			wantUpdated: []domain.StudyRecord{{
				ID:         record.ID,
				UserID:     userID,
				CategoryID: newCategoryID,
				Name:       studyRecordName(t, "Effective Go"),
				StudiedOn:  studyDate(t, today, now),
				Duration:   studyDuration(t, 90),
			}},
		},
		{name: "学習名が空", input: with(func(i *usecase.UpdateStudyRecordInput) { i.Name = "" }), wantErr: domain.ErrStudyRecordNameRequired},
		{name: "学習日が未来", input: with(func(i *usecase.UpdateStudyRecordInput) { i.StudiedOn = today.AddDate(0, 0, 1) }), wantErr: domain.ErrStudyDateInFuture},
		{name: "学習時間が範囲外", input: with(func(i *usecase.UpdateStudyRecordInput) { i.DurationMinutes = 0 }), wantErr: domain.ErrStudyDurationOutOfRange},
		{name: "メモが長すぎる", input: with(func(i *usecase.UpdateStudyRecordInput) { i.Memo = strings.Repeat("あ", 2001) }), wantErr: domain.ErrStudyMemoTooLong},
		{name: "他のユーザーの学習記録", input: with(func(i *usecase.UpdateStudyRecordInput) { i.ID = otherRecord.ID }), wantErr: domain.ErrStudyRecordNotFound},
		{name: "存在しない学習記録", input: with(func(i *usecase.UpdateStudyRecordInput) { i.ID = uuid.NewV7() }), wantErr: domain.ErrStudyRecordNotFound},
		{name: "他のユーザーのカテゴリ", input: with(func(i *usecase.UpdateStudyRecordInput) { i.CategoryID = otherCategoryID }), wantErr: domain.ErrCategoryNotFound},
		{name: "存在しないカテゴリ", input: with(func(i *usecase.UpdateStudyRecordInput) { i.CategoryID = uuid.NewV7() }), wantErr: domain.ErrCategoryNotFound},
		{name: "学習記録の取得に失敗", input: valid, findErr: errFind, wantErr: errFind},
		{name: "カテゴリの取得に失敗", input: valid, listErr: errList, wantErr: errList},
		{name: "更新に失敗", input: valid, updateErr: errUpdate, wantErr: errUpdate},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			updater := &fakeStudyRecordUpdater{err: tc.updateErr}
			categories := &fakeCategories{categories: owned, err: tc.listErr}
			updateStudyRecord := usecase.NewUpdateStudyRecord(
				&fakeOwnedStudyRecordFinder{records: records, err: tc.findErr},
				updater,
				categories,
				fixedClock{now: now},
			)

			err := updateStudyRecord.Execute(t.Context(), tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(updater.updated, tc.wantUpdated) {
				t.Errorf("updated = %+v, want %+v", updater.updated, tc.wantUpdated)
			}
			if tc.wantErr == nil && categories.gotUserID != userID {
				t.Errorf("ListByUser() userID = %v, want %v", categories.gotUserID, userID)
			}
		})
	}
}
