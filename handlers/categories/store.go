package categories

import (
	"errors"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).CreateCategory.Execute(r, usecase.CreateCategoryInput{
		UserID: models.CurrentUser(r).ID,
		Name:   form.Name,
	})
	if errors.Is(err, domain.ErrCategoryNameTaken) {
		return web.Invalid("name", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("categories.index")
}
