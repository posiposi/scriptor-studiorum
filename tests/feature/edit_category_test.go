package feature_test

import (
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

func createNamedCategory(client *laraveltest.Client, user models.User, name string) models.Category {
	return client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = name })
}

// 照合順序では全角英数と半角英数が一致するため、保存した値は Go の文字列として比べる
func assertCategoryName(t *testing.T, client *laraveltest.Client, category models.Category, want string) {
	t.Helper()
	got, err := model.Query[models.Category]().Where("id", "=", category.ID).Pluck[string](client.Context(), "name")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != want {
		t.Errorf("name = %q, want %q", got, want)
	}
}

func TestCategoriesEdit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := createNamedCategory(client, user, "Go")

	client.ActingAs(&user).Get("/categories/" + category.ID.String() + "/edit").
		AssertOK().
		AssertInertia("Categories/Edit").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("category.id", category.ID.String()).Equals("category.name", "Go")
		})
}

func TestCategoriesUpdate(t *testing.T) {
	testCases := []struct {
		name      string
		own       []string
		others    []string
		input     string
		wantSaved string
	}{
		{name: "更新できる", input: "英語", wantSaved: "英語"},
		{name: "名前を変えずに保存する", input: "Go", wantSaved: "Go"},
		{name: "前後の空白を除いて保存する", input: "\u3000英語\u3000", wantSaved: "英語"},
		{name: "半角カナを全角にして保存する", input: "ｶﾃｺﾞﾘ", wantSaved: "カテゴリ"},
		{name: "全角英数を半角にして保存する", input: "Ｇｏ言語", wantSaved: "Go言語"},
		{name: "上限ちょうどの文字数", input: strings.Repeat("あ", 50), wantSaved: strings.Repeat("あ", 50)},
		{name: "大文字と小文字だけを変える", input: "GO", wantSaved: "GO"},
		{name: "他のユーザーが登録済みの名前", others: []string{"英語"}, input: "英語", wantSaved: "英語"},
		{name: "自分の別のカテゴリと大文字と小文字が違う名前", own: []string{"aws"}, input: "AWS", wantSaved: "AWS"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			other := client.Create(factories.User)
			category := createNamedCategory(client, user, "Go")
			for _, name := range tc.own {
				createNamedCategory(client, user, name)
			}
			for _, name := range tc.others {
				createNamedCategory(client, other, name)
			}
			path := "/categories/" + category.ID.String()

			client.ActingAs(&user).From(path+"/edit").
				Put(path, url.Values{"name": {tc.input}}).
				AssertRedirect("/categories")

			client.AssertDatabaseCount("categories", 1+len(tc.own)+len(tc.others))
			assertCategoryName(t, client, category, tc.wantSaved)
		})
	}
}

func TestCategoriesUpdateRejectsInvalidName(t *testing.T) {
	testCases := []struct {
		name      string
		own       []string
		input     string
		wantError string
	}{
		{name: "空", input: "", wantError: "カテゴリ名を入力してください"},
		{name: "空白のみ", input: "\u3000", wantError: "カテゴリ名を入力してください"},
		{name: "上限を超える文字数", input: strings.Repeat("あ", 51), wantError: "カテゴリ名は50文字以内で入力してください"},
		{name: "自分の別のカテゴリと同じ名前", own: []string{"英語"}, input: "英語", wantError: "このカテゴリ名は登録済みです"},
		{name: "正規化すると自分の別のカテゴリと同じ名前", own: []string{"カテゴリ"}, input: " ｶﾃｺﾞﾘ ", wantError: "このカテゴリ名は登録済みです"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := createNamedCategory(client, user, "Go")
			for _, name := range tc.own {
				createNamedCategory(client, user, name)
			}
			path := "/categories/" + category.ID.String()

			client.ActingAs(&user).From(path+"/edit").
				Put(path, url.Values{"name": {tc.input}}).
				AssertRedirect(path+"/edit").
				AssertInvalidMessage("name", tc.wantError)

			assertCategoryName(t, client, category, "Go")
		})
	}
}

func TestCategoriesDestroy(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := createNamedCategory(client, user, "Go")
	remaining := createNamedCategory(client, user, "英語")

	client.ActingAs(&user).From("/categories").
		Delete("/categories/" + category.ID.String()).
		AssertRedirect("/categories")

	client.AssertModelMissing(&category).AssertModelExists(&remaining)
}

func TestCategoriesDestroyRejectsCategoryInUse(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := createNamedCategory(client, user, "Go")
	record := client.Create(factories.StudyRecord.For("user", user).For("category", category))

	client.ActingAs(&user).From("/categories").
		Delete("/categories/"+category.ID.String()).
		AssertRedirect("/categories").
		AssertInvalidMessage("category", "学習記録で使用中のカテゴリは削除できません")

	client.AssertModelExists(&category).AssertModelExists(&record)
}

func TestCategoriesRejectsUnownedCategory(t *testing.T) {
	requests := map[string]func(client *laraveltest.Client, path string) *webtest.Response{
		"編集画面": func(client *laraveltest.Client, path string) *webtest.Response { return client.Get(path + "/edit") },
		"更新": func(client *laraveltest.Client, path string) *webtest.Response {
			return client.Put(path, url.Values{"name": {"英語"}})
		},
		"削除": func(client *laraveltest.Client, path string) *webtest.Response { return client.Delete(path) },
	}

	testCases := []struct {
		name   string
		target string
	}{
		{name: "他のユーザーのカテゴリ", target: "other"},
		{name: "存在しないカテゴリ", target: "missing"},
		{name: "UUID でないカテゴリ", target: "invalid"},
	}

	for _, tc := range testCases {
		for action, request := range requests {
			t.Run(tc.name+"の"+action, func(t *testing.T) {
				client := tests.New(t)
				user := client.Create(factories.User)
				other := client.Create(factories.User)
				otherCategory := createNamedCategory(client, other, "数学")
				ids := map[string]string{
					"other":   otherCategory.ID.String(),
					"missing": missingID,
					"invalid": "abc",
				}

				request(client.ActingAs(&user), "/categories/"+ids[tc.target]).AssertNotFound()

				client.AssertDatabaseCount("categories", 1)
				assertCategoryName(t, client, otherCategory, "数学")
			})
		}
	}
}

func TestCategoriesEditRequiresLogin(t *testing.T) {
	testCases := []struct {
		name    string
		request func(client *laraveltest.Client, path string) *webtest.Response
	}{
		{name: "編集画面", request: func(client *laraveltest.Client, path string) *webtest.Response { return client.Get(path + "/edit") }},
		{name: "更新", request: func(client *laraveltest.Client, path string) *webtest.Response {
			return client.Put(path, url.Values{"name": {"英語"}})
		}},
		{name: "削除", request: func(client *laraveltest.Client, path string) *webtest.Response { return client.Delete(path) }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			category := createNamedCategory(client, user, "Go")

			tc.request(client, "/categories/"+category.ID.String()).AssertRedirect("/login")

			client.AssertDatabaseCount("categories", 1)
			assertCategoryName(t, client, category, "Go")
		})
	}
}
