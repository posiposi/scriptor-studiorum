package categories

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	id, ok := categoryID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	err := services.From(r).DeleteCategory.Execute(r, models.CurrentUser(r).ID, id)
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, domain.ErrCategoryInUse) {
		return web.Invalid("category", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("categories.index")
}
