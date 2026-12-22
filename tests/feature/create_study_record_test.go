package feature_test

import (
	"fmt"
	"maps"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// 日本時間では 2026-12-22 00:00
var japanMidnight = time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)

func TestStudyRecordsCreate(t *testing.T) {
	testCases := []struct {
		name      string
		own       []string
		others    []string
		wantNames []string
	}{
		{name: "自分のカテゴリを分野の選択肢にする", own: []string{"Go", "英語"}, wantNames: []string{"Go", "英語"}},
		{name: "他のユーザーのカテゴリは選択肢にしない", own: []string{"Go"}, others: []string{"数学"}, wantNames: []string{"Go"}},
		{name: "カテゴリがない", others: []string{"数学"}, wantNames: []string{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			other := client.Create(factories.User)
			for _, name := range tc.own {
				client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = name })
			}
			for _, name := range tc.others {
				client.Create(factories.Category.For("user", other), func(c *models.Category) { c.Name = name })
			}

			client.TravelTo(japanMidnight).ActingAs(&user).Get("/study-records/create").
				AssertOK().
				AssertInertia("StudyRecords/Create").
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Count("categories", len(tc.wantNames)).Equals("today", "2026-12-22")
					for i, name := range tc.wantNames {
						props.Equals(fmt.Sprintf("categories.%d.name", i), name).Has(fmt.Sprintf("categories.%d.id", i))
					}
				})
		})
	}
}

func TestStudyRecordsStore(t *testing.T) {
	memo := "並行処理まで"

	testCases := []struct {
		name  string
		input url.Values
		want  db.Values
	}{
		{
			name:  "登録できる",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {memo}},
			want:  db.Values{"name": "A Tour of Go", "studied_on": "2026-12-21", "duration_minutes": 90, "memo": memo},
		},
		{
			name:  "メモが空",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {""}},
			want:  db.Values{"name": "A Tour of Go", "memo": nil},
		},
		{
			name:  "メモが空白のみ",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {"\u3000\n"}},
			want:  db.Values{"name": "A Tour of Go", "memo": nil},
		},
		{
			name:  "前後の空白を除いて保存する",
			input: url.Values{"name": {"\u3000A Tour of Go\u3000"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {"\u3000並行処理まで\u3000"}},
			want:  db.Values{"name": "A Tour of Go", "memo": memo},
		},
		{
			name:  "学習日の下限",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"1900-01-01"}, "duration_minutes": {"90"}},
			want:  db.Values{"studied_on": "1900-01-01"},
		},
		{
			name:  "日本時間の今日",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-22"}, "duration_minutes": {"90"}},
			want:  db.Values{"studied_on": "2026-12-22"},
		},
		{
			name:  "学習時間の下限",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"1"}},
			want:  db.Values{"duration_minutes": 1},
		},
		{
			name:  "学習時間の上限",
			input: url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"1440"}},
			want:  db.Values{"duration_minutes": 1440},
		},
		{
			name:  "上限ちょうどの文字数",
			input: url.Values{"name": {strings.Repeat("あ", 100)}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {strings.Repeat("あ", 2000)}},
			want:  db.Values{"name": strings.Repeat("あ", 100), "memo": strings.Repeat("あ", 2000)},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := client.Create(factories.Category.For("user", user))
			tc.input.Set("category_id", category.ID.String())

			client.TravelTo(japanMidnight).ActingAs(&user).From("/study-records/create").
				Post("/study-records", tc.input).
				AssertRedirect("/study-records")

			client.AssertDatabaseCount("study_records", 1)
			tc.want["user_id"] = user.ID
			tc.want["category_id"] = category.ID
			client.AssertDatabaseHas("study_records", tc.want)
		})
	}
}

func TestStudyRecordsStoreRejectsInvalidInput(t *testing.T) {
	valid := url.Values{"name": {"A Tour of Go"}, "studied_on": {"2026-12-21"}, "duration_minutes": {"90"}, "memo": {""}}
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
		{name: "学習名が全角空白のみ", input: with("name", "\u3000"), wantField: "name", wantError: "学習名を入力してください"},
		{name: "学習名が長すぎる", input: with("name", strings.Repeat("あ", 101)), wantField: "name", wantError: "学習名は100文字以内で入力してください"},
		{name: "学習日が空", input: with("studied_on", ""), wantField: "studied_on", wantError: "学習日を入力してください"},
		{name: "学習日が日付でない", input: with("studied_on", "2026-02-30"), wantField: "studied_on", wantError: "学習日は日付で入力してください"},
		{name: "学習日が日本時間の明日", input: with("studied_on", "2026-12-23"), wantField: "studied_on", wantError: "学習日に未来の日付は指定できません"},
		{name: "学習日が下限より前", input: with("studied_on", "1899-12-31"), wantField: "studied_on", wantError: "学習日は1900年1月1日以降の日付を入力してください"},
		{name: "学習日が DB に保存できない日付", input: with("studied_on", "0001-01-01"), wantField: "studied_on", wantError: "学習日は1900年1月1日以降の日付を入力してください"},
		{name: "学習時間が空", input: with("duration_minutes", ""), wantField: "duration_minutes", wantError: "学習時間を入力してください"},
		{name: "学習時間が整数でない", input: with("duration_minutes", "1.5"), wantField: "duration_minutes", wantError: "学習時間は1〜1440分で入力してください"},
		{name: "学習時間が0分", input: with("duration_minutes", "0"), wantField: "duration_minutes", wantError: "学習時間は1〜1440分で入力してください"},
		{name: "学習時間が上限を超える", input: with("duration_minutes", "1441"), wantField: "duration_minutes", wantError: "学習時間は1〜1440分で入力してください"},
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
			categoryIDs := map[string]string{
				"":        category.ID.String(),
				"empty":   "",
				"invalid": "abc",
				"other":   otherCategory.ID.String(),
				"missing": "019b4a6e-0000-7000-8000-000000000000",
			}
			input := maps.Clone(tc.input)
			input.Set("category_id", categoryIDs[tc.category])

			client.TravelTo(japanMidnight).ActingAs(&user).From("/study-records/create").
				Post("/study-records", input).
				AssertRedirect("/study-records/create").
				AssertInvalidMessage(tc.wantField, tc.wantError)

			client.AssertDatabaseEmpty("study_records")
		})
	}
}

func TestStudyRecordsStoreShowsInList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = "Go" })
	client.Create(factories.StudyRecord.For("user", user).For("category", category), func(r *models.StudyRecord) {
		r.Name = "以前の記録"
		r.StudiedOn = date.Date{Year: 2026, Month: 12, Day: 1}
	})

	client.TravelTo(japanMidnight).ActingAs(&user).Post("/study-records", url.Values{
		"name":             {"A Tour of Go"},
		"studied_on":       {"2026-12-22"},
		"duration_minutes": {"90"},
		"category_id":      {category.ID.String()},
		"memo":             {""},
	}).AssertRedirect("/study-records")

	client.ActingAs(&user).Get("/study-records").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("studyRecords.data", 2).
				Equals("studyRecords.data.0.name", "A Tour of Go").
				Equals("studyRecords.data.0.studied_on", "2026-12-22").
				Equals("studyRecords.data.0.duration_minutes", 90).
				Equals("studyRecords.data.0.category_name", "Go").
				Equals("studyRecords.data.0.memo", "")
		})
}

func TestStudyRecordsCreateRequiresLogin(t *testing.T) {
	testCases := []struct {
		name    string
		request func(client *laraveltest.Client) *webtest.Response
	}{
		{name: "登録画面", request: func(client *laraveltest.Client) *webtest.Response { return client.Get("/study-records/create") }},
		{name: "登録", request: func(client *laraveltest.Client) *webtest.Response {
			return client.Post("/study-records", url.Values{"name": {"A Tour of Go"}})
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)

			tc.request(client).AssertRedirect("/login")
			client.AssertDatabaseEmpty("study_records")
		})
	}
}
