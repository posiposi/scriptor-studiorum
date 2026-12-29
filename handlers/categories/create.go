package categories

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "カテゴリの登録"})

	return inertia.Render("Categories/Create", inertia.Props{})
}
