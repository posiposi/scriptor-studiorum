package feature_test

import (
	"maps"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const missingID = "019b4a6e-0000-7000-8000-000000000000"

func createEditableStudyRecord(client *laraveltest.Client, user models.User, category models.Category) models.StudyRecord {
	memo := "基本まで"

	return client.Create(factories.StudyRecord.For("user", user).For("category", category), func(r *models.StudyRecord) {
		r.Name = "A Tour of Go"
		r.StudiedOn = date.Date{Year: 2026, Month: 12, Day: 1}
		r.DurationMinutes = 30
		r.Memo = &memo
	})
}

func unchangedStudyRecord(record models.StudyRecord) db.Values {
	return db.Values{
		"id":               record.ID,
		"category_id":      record.CategoryID,
		"name":             "A Tour of Go",
		"studied_on":       "2026-12-01",
		"duration_minutes": 30,
		"memo":             "基本まで",
	}
}

func TestStudyRecordsEdit(t *testing.T) {
	testCases := []struct {
		name string
		memo *string
		want string
	}{
		{name: "登録済みの内容を表示する", memo: new("基本まで"), want: "基本まで"},
		{name: "メモが未登録", want: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			other := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = "Go" })
			client.Create(factories.Category.For("user", other), func(c *models.Category) { c.Name = "数学" })
			record := client.Create(factories.StudyRecord.For("user", user).For("category", category), func(r *models.StudyRecord) {
				r.Name = "A Tour of Go"
				r.StudiedOn = date.Date{Year: 2026, Month: 12, Day: 1}
				r.DurationMinutes = 30
				r.Memo = tc.memo
			})

			client.TravelTo(japanMidnight).ActingAs(&user).Get("/study-records/" + record.ID.String() + "/edit").
				AssertOK().
				AssertInertia("StudyRecords/Edit").
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Equals("studyRecord.id", record.ID.String()).
						Equals("studyRecord.name", "A Tour of Go").
						Equals("studyRecord.studied_on", "2026-12-01").
						Equals("studyRecord.duration_minutes", 30).
						Equals("studyRecord.category_id", category.ID.String()).
						Equals("studyRecord.memo", tc.want).
						Count("categories", 1).
						Equals("categories.0.id", category.ID.String()).
						Equals("categories.0.name", "Go").
						Equals("today", "2026-12-22")
				})
		})
	}
}

func TestStudyRecordsUpdate(t *testing.T) {
	memo := "並行処理まで"

	testCases := []struct {
		name  string
		input url.Values
		want  db.Values
	}{
		{
			name:  "更新できる",
			input: url.Values{"name": {"Effective Go"}, "studied_on": {"2026-12-22"}, "duration_minutes": {"90"}, "memo": {memo}},
			want:  db.Values{"name": "Effective Go", "studied_on": "2026-12-22", "duration_minutes": 90, "memo": memo},
		},
		{
			name:  "メモを空にする",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-01"}, "duration_minutes": {"30"}, "memo": {""}},
			want:  db.Values{"name": "A Tour of Go", "memo": nil},
		},
		{
			name:  "前後の空白を除いて保存する",
			input: url.Values{"name": {"\u3000Effective Go\u3000"}, "studied_on": {"2026-12-01"}, "duration_minutes": {"30"}, "memo": {"\u3000並行処理まで\u3000"}},
			want:  db.Values{"name": "Effective Go", "memo": memo},
		},
		{
			name:  "変更がない",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-01"}, "duration_minutes": {"30"}, "memo": {"基本まで"}},
			want:  db.Values{"name": "A Tour of Go", "studied_on": "2026-12-01", "duration_minutes": 30, "memo": "基本まで"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			newCategory := client.Create(factories.Category.For("user", user))
			record := createEditableStudyRecord(client, user, category)
			tc.input.Set("category_id", newCategory.ID.String())

			client.TravelTo(japanMidnight).ActingAs(&user).From("/study-records/"+record.ID.String()+"/edit").
				Put("/study-records/"+record.ID.String(), tc.input).
				AssertRedirect("/study-records")

			client.AssertDatabaseCount("study_records", 1)
			tc.want["id"] = record.ID
			tc.want["user_id"] = user.ID
			tc.want["category_id"] = newCategory.ID
			client.AssertDatabaseHas("study_records", tc.want)
		})
	}
}

func TestStudyRecordsUpdateRejectsInvalidInput(t *testing.T) {
	valid := url.Values{"name": {"Effective Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {""}}
	with := func(field, value string) url.Values {
		input := maps.Clone(valid)
		input.Set(field, value)
		return input
	}

	testCases := []struct {
		name      string
		input     url.Values
		category  string
		wantField string
		wantError string
	}{
		{name: "学習名が空", input: with("name", ""), wantField: "name", wantError: "学習名を入力してください"},
		{name: "学習名が長すぎる", input: with("name", strings.Repeat("あ", 101)), wantField: "name", wantError: "学習名は100文字以内で入力してください"},
		{name: "学習日が空", input: with("studied_on", ""), wantField: "studied_on", wantError: "学習日を入力してください"},
		{name: "学習日が日付でない", input: with("studied_on", "2026-02-30"), wantField: "studied_on", wantError: "学習日は日付で入力してください"},
		{name: "学習日が日本時間の明日", input: with("studied_on", "2026-12-23"), wantField: "studied_on", wantError: "学習日に未来の日付は指定できません"},
		{name: "学習日が下限より前", input: with("studied_on", "1899-12-31"), wantField: "studied_on", wantError: "学習日は1900年1月1日以降の日付を入力してください"},
		{name: "学習時間が空", input: with("duration_minutes", ""), wantField: "duration_minutes", wantError: "学習時間を入力してください"},
		{name: "学習時間が範囲外", input: with("duration_minutes", "1441"), wantField: "duration_minutes", wantError: "学習時間は1〜1440分で入力してください"},
		{name: "メモが長すぎる", input: with("memo", strings.Repeat("あ", 2001)), wantField: "memo", wantError: "メモは2000文字以内で入力してください"},
		{name: "分野が空", input: valid, category: "empty", wantField: "category_id", wantError: "分野を選択してください"},
		{name: "分野が UUID でない", input: valid, category: "invalid", wantField: "category_id", wantError: "選択した分野は存在しません"},
		{name: "分野が他のユーザーのカテゴリ", input: valid, category: "other", wantField: "category_id", wantError: "選択した分野は存在しません"},
		{name: "分野が存在しないカテゴリ", input: valid, category: "missing", wantField: "category_id", wantError: "選択した分野は存在しません"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			other := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			otherCategory := client.Create(factories.Category.For("user", other))
			record := createEditableStudyRecord(client, user, category)
			categoryIDs := map[string]string{
				"":        category.ID.String(),
				"empty":   "",
				"invalid": "abc",
				"other":   otherCategory.ID.String(),
				"missing": missingID,
			}
			input := maps.Clone(tc.input)
			input.Set("category_id", categoryIDs[tc.category])
			editPath := "/study-records/" + record.ID.String() + "/edit"

			client.TravelTo(japanMidnight).ActingAs(&user).From(editPath).
				Put("/study-records/"+record.ID.String(), input).
				AssertRedirect(editPath).
				AssertInvalidMessage(tc.wantField, tc.wantError)

			client.AssertDatabaseHas("study_records", unchangedStudyRecord(record))
		})
	}
}

func TestStudyRecordsDestroy(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	record := createEditableStudyRecord(client, user, category)
	remaining := createEditableStudyRecord(client, user, category)

	client.ActingAs(&user).From("/study-records").
		Delete("/study-records/" + record.ID.String()).
		AssertRedirect("/study-records")

	client.AssertModelMissing(&record).AssertModelExists(&remaining)
}

func TestStudyRecordsRejectsUnownedRecord(t *testing.T) {
	requests := map[string]func(client *laraveltest.Client, path, categoryID string) *webtest.Response{
		"編集画面": func(client *laraveltest.Client, path, _ string) *webtest.Response {
			return client.Get(path + "/edit")
		},
		"更新": func(client *laraveltest.Client, path, categoryID string) *webtest.Response {
			return client.Put(path, url.Values{
				"name":             {"Effective Go"},
				"studied_on":       {"2026-12-21"},
				"duration_minutes": {"90"},
				"category_id":      {categoryID},
				"memo":             {""},
			})
		},
		"削除": func(client *laraveltest.Client, path, _ string) *webtest.Response {
			return client.Delete(path)
		},
	}

	testCases := []struct {
		name   string
		target string
	}{
		{name: "他のユーザーの学習記録", target: "other"},
		{name: "存在しない学習記録", target: "missing"},
		{name: "UUID でない学習記録", target: "invalid"},
	}

	for _, tc := range testCases {
		for action, request := range requests {
			t.Run(tc.name+"の"+action, func(t *testing.T) {
				client := tests.New(t)
				user := client.Create(factories.User)
				other := client.Create(factories.User)
				category := client.Create(factories.Category.For("user", user))
				otherCategory := client.Create(factories.Category.For("user", other))
				otherRecord := createEditableStudyRecord(client, other, otherCategory)
				ids := map[string]string{
					"other":   otherRecord.ID.String(),
					"missing": missingID,
					"invalid": "abc",
				}

				request(client.TravelTo(japanMidnight).ActingAs(&user), "/study-records/"+ids[tc.target], category.ID.String()).
					AssertNotFound()

				client.AssertDatabaseCount("study_records", 1)
				client.AssertDatabaseHas("study_records", unchangedStudyRecord(otherRecord))
			})
		}
	}
}

func TestStudyRecordsEditRequiresLogin(t *testing.T) {
	testCases := []struct {
		name    string
		request func(client *laraveltest.Client, path string) *webtest.Response
	}{
		{name: "編集画面", request: func(client *laraveltest.Client, path string) *webtest.Response { return client.Get(path + "/edit") }},
		{name: "更新", request: func(client *laraveltest.Client, path string) *webtest.Response {
			return client.Put(path, url.Values{"name": {"Effective Go"}})
		}},
		{name: "削除", request: func(client *laraveltest.Client, path string) *webtest.Response { return client.Delete(path) }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			record := createEditableStudyRecord(client, user, category)

			tc.request(client, "/study-records/"+record.ID.String()).AssertRedirect("/login")

			client.AssertDatabaseHas("study_records", unchangedStudyRecord(record))
		})
	}
}
