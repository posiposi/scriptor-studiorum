package categories

import (
	"context"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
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

func categoryID(r *web.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("category"))

	return id, err == nil
}
