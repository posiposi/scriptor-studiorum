package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var failedLoginLimit = rate.PerMinute(5)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("メールアドレスを入力してください"),
			rule.Email.Message("メールアドレスの形式で入力してください"),
		),
		rule.Field(&f.Password, rule.Required.Message("パスワードを入力してください")),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "ログイン"})

	return inertia.Render("Sessions/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limitKey := "login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, limitKey, failedLoginLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "ログインの試行回数が多すぎます。:seconds 秒後にもう一度お試しください"))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, limitKey, failedLoginLimit); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", "メールアドレスまたはパスワードが正しくありません")
	}

	if err := rate.Clear(r, limitKey); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
