package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCategoriesIndex(t *testing.T) {
	testCases := []struct {
		name      string
		own       []string
		others    []string
		wantNames []string
	}{
		{name: "自分のカテゴリを作成順に表示する", own: []string{"Go", "英語", "AWS"}, wantNames: []string{"Go", "英語", "AWS"}},
		{name: "他のユーザーのカテゴリは表示しない", own: []string{"Go"}, others: []string{"数学"}, wantNames: []string{"Go"}},
		{name: "カテゴリがない", others: []string{"数学"}, wantNames: []string{}},
		{
			name:      "登録時の規則を満たさない名前も保存されたまま表示する",
			own:       []string{"Go", strings.Repeat("㌀", 20), " "},
			wantNames: []string{"Go", strings.Repeat("㌀", 20), " "},
		},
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

			client.ActingAs(&user).Get("/categories").
				AssertOK().
				AssertInertia("Categories/Index").
				AssertInertiaMatches(func(props *webtest.JSON) {
					props.Count("categories", len(tc.wantNames))
					for i, name := range tc.wantNames {
						props.Equals(fmt.Sprintf("categories.%d.name", i), name)
					}
					if len(tc.wantNames) > 0 {
						props.Each("categories", func(category *webtest.JSON) {
							category.Has("id").Has("name")
						})
					}
				})
		})
	}
}

func TestCategoriesIndexRequiresLogin(t *testing.T) {
	tests.New(t).Get("/categories").AssertRedirect("/login")
}

func TestCategoriesCreate(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/categories/create").AssertOK().AssertInertia("Categories/Create")
}

func TestCategoriesStore(t *testing.T) {
	testCases := []struct {
		name      string
		own       []string
		others    []string
		input     string
		wantSaved string
		wantError string
	}{
		{name: "登録できる", input: "Go", wantSaved: "Go"},
		{name: "前後の空白を除いて保存する", input: "  Go  ", wantSaved: "Go"},
		{name: "半角カナを全角にして保存する", input: "ｶﾃｺﾞﾘ", wantSaved: "カテゴリ"},
		{name: "全角英数を半角にして保存する", input: "Ｇｏ", wantSaved: "Go"},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 50), wantSaved: strings.Repeat("あ", 50)},
		{name: "他のユーザーが登録済みの名前", others: []string{"Go"}, input: "Go", wantSaved: "Go"},
		{name: "大文字と小文字が違う名前", own: []string{"Go"}, input: "go", wantSaved: "go"},
		{name: "濁点の有無が違う名前", own: []string{"ハック"}, input: "バック", wantSaved: "バック"},
		{name: "ひらがなとカタカナが違う名前", own: []string{"はっく"}, input: "ハック", wantSaved: "ハック"},
		{name: "空", input: "", wantError: "カテゴリ名を入力してください"},
		{name: "全角空白のみ", input: "\u3000", wantError: "カテゴリ名を入力してください"},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 51), wantError: "カテゴリ名は50文字以内で入力してください"},
		{name: "登録済みの名前", own: []string{"Go"}, input: "Go", wantError: "このカテゴリ名は登録済みです"},
		{name: "前後の空白を除くと登録済みの名前", own: []string{"Go"}, input: " Go ", wantError: "このカテゴリ名は登録済みです"},
		{name: "半角カナにすると登録済みの名前", own: []string{"カテゴリ"}, input: "ｶﾃｺﾞﾘ", wantError: "このカテゴリ名は登録済みです"},
		{name: "全角英数にすると登録済みの名前", own: []string{"Go"}, input: "Ｇｏ", wantError: "このカテゴリ名は登録済みです"},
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

			res := client.ActingAs(&user).From("/categories/create").Post("/categories", url.Values{"name": {tc.input}})

			if tc.wantError != "" {
				res.AssertRedirect("/categories/create").AssertInvalidMessage("name", tc.wantError)
				client.AssertDatabaseCount("categories", len(tc.own)+len(tc.others))
				return
			}

			res.AssertRedirect("/categories")
			client.AssertDatabaseCount("categories", len(tc.own)+len(tc.others)+1)
			// 照合順序では全角英数と半角英数が一致するため、保存した値は Go の文字列として比べる
			names, err := model.Query[models.Category]().Where("user_id", "=", user.ID).OrderBy("id").Pluck[string](client.Context(), "name")
			if err != nil {
				t.Fatal(err)
			}
			if got := names[len(names)-1]; got != tc.wantSaved {
				t.Errorf("saved name = %q, want %q", got, tc.wantSaved)
			}
		})
	}
}

func TestCategoriesCreateRequiresLogin(t *testing.T) {
	testCases := []struct {
		name    string
		request func(client *laraveltest.Client) *webtest.Response
	}{
		{name: "登録画面", request: func(client *laraveltest.Client) *webtest.Response { return client.Get("/categories/create") }},
		{name: "登録", request: func(client *laraveltest.Client) *webtest.Response {
			return client.Post("/categories", url.Values{"name": {"Go"}})
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)

			tc.request(client).AssertRedirect("/login")
			client.AssertDatabaseEmpty("categories")
		})
	}
}
