package categories

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "カテゴリ"})

	list, err := services.From(r).ListCategories.Execute(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	categories := make([]category, 0, len(list))
	for _, c := range list {
		categories = append(categories, category{ID: c.ID, Name: c.Name.String()})
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}
