package studyrecords

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
)

type category struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type StudyRecordForm struct {
	Name            string    `json:"name"`
	StudiedOn       date.Date `json:"studied_on"`
	DurationMinutes int       `json:"duration_minutes"`
	CategoryID      uuid.UUID `json:"category_id"`
	Memo            *string   `json:"memo"`
}

func (f *StudyRecordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(domain.ErrStudyRecordNameRequired.Error()),
			domainRule(func(context.Context) error {
				_, err := domain.NewStudyRecordName(f.Name)
				return err
			}),
		),
		rule.Field(&f.StudiedOn,
			rule.Required.Message("学習日を入力してください"),
			domainRule(func(ctx context.Context) error {
				_, err := domain.NewStudyDate(f.StudiedOn.In(time.UTC), date.Now(ctx))
				return err
			}),
		).Invalid("学習日は日付で入力してください"),
		rule.Field(&f.DurationMinutes,
			rule.Required.Message("学習時間を入力してください"),
			domainRule(func(context.Context) error {
				_, err := domain.NewStudyDuration(f.DurationMinutes)
				return err
			}),
		).Invalid(domain.ErrStudyDurationOutOfRange.Error()),
		rule.Field(&f.CategoryID,
			rule.Required.Message("分野を選択してください"),
		).Invalid(domain.ErrCategoryNotFound.Error()),
		rule.Field(&f.Memo,
			domainRule(func(context.Context) error {
				_, err := domain.NewStudyMemo(*f.Memo)
				return err
			}),
		),
	)
}

func (f *StudyRecordForm) memo() string {
	if f.Memo == nil {
		return ""
	}

	return *f.Memo
}

func domainRule(check func(ctx context.Context) error) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		if err := check(ctx); err != nil {
			return field.Fail(err.Error())
		}

		return nil
	})
}

func studyRecordID(r *web.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("study_record"))

	return id, err == nil
}

func categoryOptions(r *web.Request) ([]category, error) {
	list, err := services.From(r).ListCategories.Execute(r, models.CurrentUser(r).ID)
	if err != nil {
		return nil, err
	}

	categories := make([]category, 0, len(list))
	for _, c := range list {
		categories = append(categories, category{ID: c.ID, Name: c.Name.String()})
	}

	return categories, nil
}
