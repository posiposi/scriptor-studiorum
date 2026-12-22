package categories

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

type category struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type CategoryForm struct {
	Name string `json:"name"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(domain.ErrCategoryNameRequired.Error()),
			rule.Func(validName),
		),
	)
}

func validName(_ context.Context, field validation.Field) error {
	if _, err := domain.NewCategoryName(field.String()); err != nil {
		return field.Fail(err.Error())
	}

	return nil
}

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

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "カテゴリの登録"})

	return inertia.Render("Categories/Create", inertia.Props{})
}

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

func categoryID(r *web.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("category"))

	return id, err == nil
}
