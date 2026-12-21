package categories

import (
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type category struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "カテゴリ"})

	list, err := services.From(r).ListCategories.Execute(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	categories := make([]category, 0, len(list))
	for _, c := range list {
		categories = append(categories, category{ID: c.ID, Name: c.Name})
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}
