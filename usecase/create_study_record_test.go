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

type fakeStudyRecordSaver struct {
	saved []domain.StudyRecord
	err   error
}

func (f *fakeStudyRecordSaver) Save(_ context.Context, record domain.StudyRecord) error {
	if f.err != nil {
		return f.err
	}
	f.saved = append(f.saved, record)

	return nil
}

type fakeOwnedCategoryChecker struct {
	owned         map[uuid.UUID]uuid.UUID
	err           error
	gotUserID     uuid.UUID
	gotCategoryID uuid.UUID
}

func (f *fakeOwnedCategoryChecker) ExistsForUser(_ context.Context, userID, categoryID uuid.UUID) (bool, error) {
	f.gotUserID = userID
	f.gotCategoryID = categoryID
	if f.err != nil {
		return false, f.err
	}

	return f.owned[categoryID] == userID, nil
}

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now(context.Context) time.Time {
	return c.now
}

func TestCreateStudyRecord(t *testing.T) {
	errSave := errors.New("save failed")
	errCheck := errors.New("check failed")
	userID := uuid.NewV7()
	otherUserID := uuid.NewV7()
	categoryID := uuid.NewV7()
	otherCategoryID := uuid.NewV7()
	owned := map[uuid.UUID]uuid.UUID{categoryID: userID, otherCategoryID: otherUserID}
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	today := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	valid := usecase.CreateStudyRecordInput{
		UserID:          userID,
		CategoryID:      categoryID,
		Name:            " A Tour of Go ",
		StudiedOn:       today,
		DurationMinutes: 90,
		Memo:            " 並行処理まで ",
	}
	with := func(change func(*usecase.CreateStudyRecordInput)) usecase.CreateStudyRecordInput {
		input := valid
		change(&input)
		return input
	}

	testCases := []struct {
		name      string
		input     usecase.CreateStudyRecordInput
		checkErr  error
		saveErr   error
		wantSaved []domain.StudyRecord
		wantErr   error
	}{
		{
			name:  "登録できる",
			input: valid,
			wantSaved: []domain.StudyRecord{{
				UserID:     userID,
				CategoryID: categoryID,
				Name:       studyRecordName(t, "A Tour of Go"),
				StudiedOn:  studyDate(t, today, now),
				Duration:   studyDuration(t, 90),
				Memo:       studyMemo(t, "並行処理まで"),
			}},
		},
		{
			name:  "メモが空",
			input: with(func(i *usecase.CreateStudyRecordInput) { i.Memo = "" }),
			wantSaved: []domain.StudyRecord{{
				UserID:     userID,
				CategoryID: categoryID,
				Name:       studyRecordName(t, "A Tour of Go"),
				StudiedOn:  studyDate(t, today, now),
				Duration:   studyDuration(t, 90),
			}},
		},
		{name: "学習名が空", input: with(func(i *usecase.CreateStudyRecordInput) { i.Name = "" }), wantErr: domain.ErrStudyRecordNameRequired},
		{name: "学習日が未来", input: with(func(i *usecase.CreateStudyRecordInput) { i.StudiedOn = today.AddDate(0, 0, 1) }), wantErr: domain.ErrStudyDateInFuture},
		{name: "学習時間が範囲外", input: with(func(i *usecase.CreateStudyRecordInput) { i.DurationMinutes = 0 }), wantErr: domain.ErrStudyDurationOutOfRange},
		{name: "メモが長すぎる", input: with(func(i *usecase.CreateStudyRecordInput) { i.Memo = strings.Repeat("あ", 2001) }), wantErr: domain.ErrStudyMemoTooLong},
		{name: "他のユーザーのカテゴリ", input: with(func(i *usecase.CreateStudyRecordInput) { i.CategoryID = otherCategoryID }), wantErr: domain.ErrCategoryNotFound},
		{name: "存在しないカテゴリ", input: with(func(i *usecase.CreateStudyRecordInput) { i.CategoryID = uuid.NewV7() }), wantErr: domain.ErrCategoryNotFound},
		{name: "カテゴリの確認に失敗", input: valid, checkErr: errCheck, wantErr: errCheck},
		{name: "保存に失敗", input: valid, saveErr: errSave, wantErr: errSave},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			records := &fakeStudyRecordSaver{err: tc.saveErr}
			categories := &fakeOwnedCategoryChecker{owned: owned, err: tc.checkErr}
			createStudyRecord := usecase.NewCreateStudyRecord(records, categories, fixedClock{now: now})

			err := createStudyRecord.Execute(t.Context(), tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if !reflect.DeepEqual(records.saved, tc.wantSaved) {
				t.Errorf("saved = %+v, want %+v", records.saved, tc.wantSaved)
			}
		})
	}
}

func studyRecordName(t *testing.T, s string) domain.StudyRecordName {
	t.Helper()
	name, err := domain.NewStudyRecordName(s)
	if err != nil {
		t.Fatal(err)
	}

	return name
}

func studyDate(t *testing.T, studiedOn, now time.Time) domain.StudyDate {
	t.Helper()
	d, err := domain.NewStudyDate(studiedOn, now)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func studyDuration(t *testing.T, minutes int) domain.StudyDuration {
	t.Helper()
	d, err := domain.NewStudyDuration(minutes)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func studyMemo(t *testing.T, s string) domain.StudyMemo {
	t.Helper()
	m, err := domain.NewStudyMemo(s)
	if err != nil {
		t.Fatal(err)
	}

	return m
}
