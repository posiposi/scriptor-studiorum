package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCreateUserCommand(t *testing.T) {
	testCases := []struct {
		name         string
		input        string
		email        string
		emailTaken   bool
		wantExitCode int
		wantMessage  string
	}{
		{
			name:        "作成できる",
			input:       "Learner@Example.com",
			email:       "learner@example.com",
			wantMessage: "利用者を作成しました",
		},
		{
			name:        "ドメインにアンダースコアを含む",
			input:       "learner@example_x.com",
			email:       "learner@example_x.com",
			wantMessage: "利用者を作成しました",
		},
		{
			name:         "メールアドレスが登録済み",
			input:        "Learner@Example.com",
			email:        "learner@example.com",
			emailTaken:   true,
			wantExitCode: 1,
			wantMessage:  "このメールアドレスは登録済みです",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			if tc.emailTaken {
				client.Create(factories.User, func(u *models.User) { u.Email = tc.email })
			}

			client.Command("user:create",
				laraveltest.Answer("名前", "Daichi"),
				laraveltest.Answer("メールアドレス", tc.input),
				laraveltest.Answer("パスワード", "correct-password"),
				laraveltest.Answer("パスワード（確認）", "correct-password"),
			).AssertExitCode(tc.wantExitCode).AssertErrorOutputContains(tc.wantMessage)

			client.AssertDatabaseCount("users", 1)
			if tc.emailTaken {
				return
			}

			client.AssertDatabaseHas("users", db.Values{"name": "Daichi", "email": tc.email})
			client.Post("/login", url.Values{"email": {tc.email}, "password": {"correct-password"}}).
				AssertRedirect("/").
				AssertAuthenticated()
		})
	}
}
