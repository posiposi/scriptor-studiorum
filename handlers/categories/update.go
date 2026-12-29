package categories

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

func Update(r *web.Request) *web.Response {
	id, ok := categoryID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).UpdateCategory.Execute(r, usecase.UpdateCategoryInput{
		ID:     id,
		UserID: models.CurrentUser(r).ID,
		Name:   form.Name,
	})
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, domain.ErrCategoryNameTaken) {
		return web.Invalid("name", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("categories.index")
}
