package categories

import (
	"context"
	"errors"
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

type StoreCategory struct {
	Name string `json:"name"`
}

func (f *StoreCategory) Rules() validation.Rules {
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
	form, err := r.Validate[StoreCategory]()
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
