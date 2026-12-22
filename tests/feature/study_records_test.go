package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudyRecordsIndex(t *testing.T) {
	testCases := []struct {
		name      string
		own       []models.StudyRecord
		others    []models.StudyRecord
		wantNames []string
	}{
		{
			name: "学習日の新しい順に並べ同じ日は登録の新しい順にする",
			own: []models.StudyRecord{
				{Name: "1日目", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 1}},
				{Name: "3日目の1件目", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 3}},
				{Name: "2日目", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 2}},
				{Name: "3日目の2件目", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 3}},
			},
			wantNames: []string{"3日目の2件目", "3日目の1件目", "2日目", "1日目"},
		},
		{
			name:      "他のユーザーの学習記録は表示しない",
			own:       []models.StudyRecord{{Name: "自分の記録", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 1}}},
			others:    []models.StudyRecord{{Name: "他人の記録", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 2}}},
			wantNames: []string{"自分の記録"},
		},
		{
			name:      "学習記録がない",
			others:    []models.StudyRecord{{Name: "他人の記録", StudiedOn: date.Date{Year: 2026, Month: 12, Day: 2}}},
			wantNames: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			other := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			otherCategory := client.Create(factories.Category.For("user", other))
			for _, record := range tc.own {
				client.Create(factories.StudyRecord.For("user", user).For("category", category), nameAndDate(record))
			}
			for _, record := range tc.others {
				client.Create(factories.StudyRecord.For("user", other).For("category", otherCategory), nameAndDate(record))
			}

			client.ActingAs(&user).Get("/study-records").
				AssertOK().
				AssertInertia("StudyRecords/Index").
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Count("studyRecords.data", len(tc.wantNames)).Equals("studyRecords.total", len(tc.wantNames))
					for i, name := range tc.wantNames {
						props.Equals(fmt.Sprintf("studyRecords.data.%d.name", i), name)
					}
				})
		})
	}
}

func TestStudyRecordsIndexShowsFields(t *testing.T) {
	memo := "並行処理まで"

	testCases := []struct {
		name     string
		memo     *string
		wantMemo string
	}{
		{name: "メモあり", memo: &memo, wantMemo: memo},
		{name: "メモなし", memo: nil, wantMemo: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = "Go" })
			record := client.Create(factories.StudyRecord.For("user", user).For("category", category), func(r *models.StudyRecord) {
				r.Name = "A Tour of Go"
				r.StudiedOn = date.Date{Year: 2026, Month: 12, Day: 21}
				r.DurationMinutes = 90
				r.Memo = tc.memo
			})

			client.ActingAs(&user).Get("/study-records").
				AssertOK().
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Equals("studyRecords.data.0.id", record.ID.String()).
						Equals("studyRecords.data.0.name", "A Tour of Go").
						Equals("studyRecords.data.0.studied_on", "2026-12-21").
						Equals("studyRecords.data.0.duration_minutes", 90).
						Equals("studyRecords.data.0.category_name", "Go").
						Equals("studyRecords.data.0.memo", tc.wantMemo)
				})
		})
	}
}

func TestStudyRecordsIndexPagination(t *testing.T) {
	testCases := []struct {
		name      string
		stored    int
		url       string
		wantCount int
		wantPage  int
		wantLast  int
		wantFirst string
	}{
		{name: "20件ちょうどは1ページに収まる", stored: 20, url: "/study-records", wantCount: 20, wantPage: 1, wantLast: 1, wantFirst: "記録20"},
		{name: "20件を超えると1ページ目に20件を表示する", stored: 21, url: "/study-records", wantCount: 20, wantPage: 1, wantLast: 2, wantFirst: "記録21"},
		{name: "2ページ目に続きを表示する", stored: 21, url: "/study-records?page=2", wantCount: 1, wantPage: 2, wantLast: 2, wantFirst: "記録01"},
		{name: "不正なページ番号は1ページ目を表示する", stored: 21, url: "/study-records?page=abc", wantCount: 20, wantPage: 1, wantLast: 2, wantFirst: "記録21"},
		{name: "最後のページより後は学習記録を返さず総件数は返す", stored: 21, url: "/study-records?page=5", wantCount: 0, wantPage: 5, wantLast: 2},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			for i := 1; i <= tc.stored; i++ {
				client.Create(factories.StudyRecord.For("user", user).For("category", category), func(r *models.StudyRecord) {
					r.Name = fmt.Sprintf("記録%02d", i)
					r.StudiedOn = date.Date{Year: 2026, Month: 1, Day: 1}.AddDays(i)
				})
			}

			client.ActingAs(&user).Get(tc.url).
				AssertOK().
				AssertInertia("StudyRecords/Index").
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Count("studyRecords.data", tc.wantCount).
						Equals("studyRecords.current_page", tc.wantPage).
						Equals("studyRecords.last_page", tc.wantLast).
						Equals("studyRecords.per_page", 20).
						Equals("studyRecords.total", tc.stored).
						Equals("studyRecords.first_page_url", "http://example.com/study-records?page=1")
					if tc.wantFirst != "" {
						props.Equals("studyRecords.data.0.name", tc.wantFirst)
					}
				})
		})
	}
}

func TestStudyRecordsIndexRequiresLogin(t *testing.T) {
	tests.New(t).Get("/study-records").AssertRedirect("/login")
}

func nameAndDate(want models.StudyRecord) func(*models.StudyRecord) {
	return func(r *models.StudyRecord) {
		r.Name = want.Name
		r.StudiedOn = want.StudiedOn
	}
}
