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

type fakeStudyRecords struct {
	records   []domain.StudyRecord
	total     int
	err       error
	gotUserID uuid.UUID
	gotOffset int
	gotLimit  int
}

func (f *fakeStudyRecords) ListByUser(_ context.Context, userID uuid.UUID, offset, limit int) ([]domain.StudyRecord, int, error) {
	f.gotUserID = userID
	f.gotOffset = offset
	f.gotLimit = limit
	if f.err != nil {
		return nil, 0, f.err
	}

	return f.records, f.total, nil
}

func TestListStudyRecords(t *testing.T) {
	errList := errors.New("list failed")
	userID := uuid.NewV7()
	golang := domain.Category{ID: uuid.NewV7(), UserID: userID, Name: categoryName(t, "Go")}
	english := domain.Category{ID: uuid.NewV7(), UserID: userID, Name: categoryName(t, "英語")}
	tour := domain.StudyRecord{
		ID:         uuid.NewV7(),
		UserID:     userID,
		CategoryID: golang.ID,
		Name:       domain.RestoreStudyRecordName("A Tour of Go"),
		StudiedOn:  domain.RestoreStudyDate(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)),
		Duration:   domain.RestoreStudyDuration(90),
		Memo:       domain.RestoreStudyMemo("並行処理まで"),
	}
	vocabulary := domain.StudyRecord{
		ID:         uuid.NewV7(),
		UserID:     userID,
		CategoryID: english.ID,
		Name:       domain.RestoreStudyRecordName("英単語"),
		StudiedOn:  domain.RestoreStudyDate(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)),
		Duration:   domain.RestoreStudyDuration(30),
	}
	orphan := domain.StudyRecord{ID: uuid.NewV7(), UserID: userID, CategoryID: uuid.NewV7(), Name: domain.RestoreStudyRecordName("不明")}

	testCases := []struct {
		name          string
		records       []domain.StudyRecord
		total         int
		listErr       error
		categories    []domain.Category
		categoriesErr error
		want          usecase.ListStudyRecordsOutput
		wantErr       error
		wantAnyErr    bool
	}{
		{
			name:       "学習記録を分野の名前と合わせて返す",
			records:    []domain.StudyRecord{tour, vocabulary},
			total:      25,
			categories: []domain.Category{golang, english},
			want: usecase.ListStudyRecordsOutput{
				Records: []usecase.StudyRecordSummary{
					{Record: tour, CategoryName: golang.Name},
					{Record: vocabulary, CategoryName: english.Name},
				},
				Total: 25,
			},
		},
		{
			name:       "学習記録がない",
			categories: []domain.Category{golang},
			want:       usecase.ListStudyRecordsOutput{Records: []usecase.StudyRecordSummary{}},
		},
		{name: "学習記録の取得に失敗", listErr: errList, wantErr: errList},
		{name: "カテゴリの取得に失敗", records: []domain.StudyRecord{tour}, total: 1, categoriesErr: errList, wantErr: errList},
		{name: "分野がユーザーのカテゴリにない", records: []domain.StudyRecord{orphan}, total: 1, categories: []domain.Category{golang}, wantAnyErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			records := &fakeStudyRecords{records: tc.records, total: tc.total, err: tc.listErr}
			categories := &fakeCategories{categories: tc.categories, err: tc.categoriesErr}
			listStudyRecords := usecase.NewListStudyRecords(records, categories)

			got, err := listStudyRecords.Execute(t.Context(), usecase.ListStudyRecordsInput{UserID: userID, Offset: 20, Limit: 20})

			if tc.wantAnyErr {
				if err == nil {
					t.Fatal("Execute() error = nil, want error")
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tc.wantErr)
			}
			if records.gotUserID != userID || records.gotOffset != 20 || records.gotLimit != 20 {
				t.Errorf("ListByUser() args = (%v, %d, %d), want (%v, 20, 20)", records.gotUserID, records.gotOffset, records.gotLimit, userID)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Execute() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
