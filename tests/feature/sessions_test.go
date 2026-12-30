package feature_test

import (
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLogin(t *testing.T) {
	const email = "learner@example.com"

	testCases := []struct {
		name         string
		email        string
		password     string
		wantLoggedIn bool
		wantErrors   map[string]string
	}{
		{
			name:         "正しい認証情報",
			email:        email,
			password:     "password",
			wantLoggedIn: true,
		},
		{
			name:         "メールアドレスの大文字は区別しない",
			email:        "Learner@Example.com",
			password:     "password",
			wantLoggedIn: true,
		},
		{
			name:       "パスワードが違う",
			email:      email,
			password:   "wrong-password",
			wantErrors: map[string]string{"email": "メールアドレスまたはパスワードが正しくありません"},
		},
		{
			name:       "登録されていないメールアドレス",
			email:      "unknown@example.com",
			password:   "password",
			wantErrors: map[string]string{"email": "メールアドレスまたはパスワードが正しくありません"},
		},
		{
			name:       "アクセント記号だけが違うメールアドレス",
			email:      "lëarner@example.com",
			password:   "password",
			wantErrors: map[string]string{"email": "メールアドレスの形式で入力してください"},
		},
		{
			name:       "メールアドレスの形式が不正",
			email:      "learner",
			password:   "password",
			wantErrors: map[string]string{"email": "メールアドレスの形式で入力してください"},
		},
		{
			name: "未入力",
			wantErrors: map[string]string{
				"email":    "メールアドレスを入力してください",
				"password": "パスワードを入力してください",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User, func(u *models.User) { u.Email = email })

			res := client.From("/login").Post("/login", url.Values{
				"email":    {tc.email},
				"password": {tc.password},
			})

			if tc.wantLoggedIn {
				res.AssertRedirect("/").AssertAuthenticatedAs(&user)
				return
			}

			res.AssertRedirect("/login").AssertGuest()
			for field, message := range tc.wantErrors {
				res.AssertInvalidMessage(field, message)
			}
		})
	}
}

func TestLoginThrottling(t *testing.T) {
	testCases := []struct {
		name         string
		failures     int
		wait         time.Duration
		wantLoggedIn bool
	}{
		{name: "上限の手前ではログインできる", failures: 4, wantLoggedIn: true},
		{name: "上限に達するとログインできない", failures: 5},
		{name: "時間が経つと再びログインできる", failures: 5, wait: 2 * time.Minute, wantLoggedIn: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			login := func(password string) url.Values {
				return url.Values{"email": {user.Email}, "password": {password}}
			}

			for range tc.failures {
				client.From("/login").Post("/login", login("wrong-password")).AssertGuest()
			}
			client.Travel(tc.wait)

			res := client.From("/login").Post("/login", login("password"))

			if tc.wantLoggedIn {
				res.AssertAuthenticatedAs(&user)
				return
			}

			res.AssertGuest().AssertInvalidMessage("email", "ログインの試行回数が多すぎます")
		})
	}
}

func TestLoginThrottlingConcurrentRequests(t *testing.T) {
	const (
		requests = 20
		limit    = 5
	)
	client := tests.New(t)
	user := client.Create(factories.User)
	form := url.Values{"email": {user.Email}, "password": {"wrong-password"}}

	browsers := make([]*laraveltest.Client, requests)
	for i := range browsers {
		browsers[i] = client.NewBrowser().WithHeader("Accept", "application/json")
	}

	var checked atomic.Int64
	var wg sync.WaitGroup
	for _, browser := range browsers {
		wg.Go(func() {
			if strings.Contains(browser.Post("/login", form).Body, "メールアドレスまたはパスワードが正しくありません") {
				checked.Add(1)
			}
		})
	}
	wg.Wait()

	if got := checked.Load(); got != limit {
		t.Errorf("照合されたパスワードの数 = %d, want %d", got, limit)
	}
}

func TestPageAccess(t *testing.T) {
	testCases := []struct {
		name          string
		path          string
		loggedIn      bool
		wantRedirect  string
		wantComponent string
	}{
		{name: "未ログインでログイン画面", path: "/login", wantComponent: "Sessions/Create"},
		{name: "未ログインでダッシュボード", path: "/", wantRedirect: "/login"},
		{name: "ログイン済みでログイン画面", path: "/login", loggedIn: true, wantRedirect: "/"},
		{name: "ログイン済みでダッシュボード", path: "/", loggedIn: true, wantComponent: "Dashboard"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			if tc.loggedIn {
				user := client.Create(factories.User)
				client = client.ActingAs(&user)
			}

			res := client.Get(tc.path)

			if tc.wantRedirect != "" {
				res.AssertRedirect(tc.wantRedirect)
				return
			}

			res.AssertOK().AssertInertia(tc.wantComponent)
		})
	}
}

func TestLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	client.Delete("/logout").AssertRedirect("/login").AssertGuest()

	client.Get("/").AssertRedirect("/login")
}

func TestVerbPathsAreNotFound(t *testing.T) {
	get := func(path string) func(client *laraveltest.Client) *webtest.Response {
		return func(client *laraveltest.Client) *webtest.Response { return client.Get(path) }
	}

	testCases := []struct {
		name     string
		request  func(client *laraveltest.Client) *webtest.Response
		loggedIn bool
	}{
		{name: "カテゴリの登録画面", request: get("/categories/create"), loggedIn: true},
		{name: "カテゴリの編集画面", request: get("/categories/" + missingID + "/edit"), loggedIn: true},
		{name: "学習記録の登録画面", request: get("/study-records/create"), loggedIn: true},
		{name: "学習記録の編集画面", request: get("/study-records/" + missingID + "/edit"), loggedIn: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			if tc.loggedIn {
				user := client.Create(factories.User)
				client = client.ActingAs(&user)
			}

			tc.request(client).AssertNotFound()
		})
	}
}
