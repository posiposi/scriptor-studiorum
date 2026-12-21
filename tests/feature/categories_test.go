package feature_test

import (
	"fmt"
	"testing"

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
