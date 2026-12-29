package categories

import (
	"errors"
	"net/http"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
)

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "カテゴリの編集"})

	id, ok := categoryID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	c, err := services.From(r).GetCategory.Execute(r, models.CurrentUser(r).ID, id)
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Edit", inertia.Props{
		"category": category{ID: c.ID, Name: c.Name.String()},
	})
}
