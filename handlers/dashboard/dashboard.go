package dashboard

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "ダッシュボード"})

	return inertia.Render("Dashboard", inertia.Props{"userName": models.CurrentUser(r).Name})
}
