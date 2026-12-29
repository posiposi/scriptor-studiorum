package sessions

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "ログイン"})

	return inertia.Render("Sessions/Create", inertia.Props{})
}
