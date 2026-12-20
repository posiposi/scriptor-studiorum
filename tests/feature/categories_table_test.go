package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCategoriesTableUniqueName(t *testing.T) {
	testCases := []struct {
		name          string
		existing      string
		input         string
		otherUser     bool
		wantViolation bool
	}{
		{name: "同じ名前", existing: "Go", input: "Go", wantViolation: true},
		{name: "全角と半角だけが異なる", existing: "Go", input: "Ｇｏ", wantViolation: true},
		{name: "別のユーザーの同じ名前", existing: "Go", input: "Go", otherUser: true},
		{name: "大文字と小文字だけが異なる", existing: "Go", input: "go"},
		{name: "濁点の有無だけが異なる", existing: "ハック", input: "バック"},
		{name: "ひらがなとカタカナだけが異なる", existing: "はっく", input: "ハック"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			client.Create(factories.Category.For("user", user), func(c *models.Category) { c.Name = tc.existing })

			owner := user
			if tc.otherUser {
				owner = client.Create(factories.User)
			}

			err := model.Create(client.Context(), &models.Category{UserID: owner.ID, Name: tc.input})

			if got := db.IsUniqueViolation(err); got != tc.wantViolation {
				t.Fatalf("IsUniqueViolation = %v, want %v (err: %v)", got, tc.wantViolation, err)
			}
			if !tc.wantViolation && err != nil {
				t.Fatalf("model.Create() error = %v", err)
			}
		})
	}
}

func TestCategoriesTableNameLength(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "50文字", input: strings.Repeat("あ", 50)},
		{name: "51文字", input: strings.Repeat("あ", 51), wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			err := model.Create(client.Context(), &models.Category{UserID: user.ID, Name: tc.input})

			if (err != nil) != tc.wantErr {
				t.Fatalf("model.Create() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
