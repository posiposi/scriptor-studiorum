package studyrecords

import (
	"context"
	"errors"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

const perPage = 20

type studyRecord struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	StudiedOn       string    `json:"studied_on"`
	DurationMinutes int       `json:"duration_minutes"`
	CategoryName    string    `json:"category_name"`
	Memo            string    `json:"memo"`
}

type category struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type StoreStudyRecord struct {
	Name            string    `json:"name"`
	StudiedOn       date.Date `json:"studied_on"`
	DurationMinutes int       `json:"duration_minutes"`
	CategoryID      uuid.UUID `json:"category_id"`
	Memo            *string   `json:"memo"`
}

func (f *StoreStudyRecord) Rules() validation.Rules {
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

func domainRule(check func(ctx context.Context) error) validation.Rule {
	return rule.Func(func(ctx context.Context, field validation.Field) error {
		if err := check(ctx); err != nil {
			return field.Fail(err.Error())
		}

		return nil
	})
}

func Index(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "学習記録"})

	page := r.Page(perPage)
	list, err := services.From(r).ListStudyRecords.Execute(r, usecase.ListStudyRecordsInput{
		UserID: models.CurrentUser(r).ID,
		Offset: page.Offset(),
		Limit:  page.Size,
	})
	if err != nil {
		return web.Fail(err)
	}

	studyRecords := make([]studyRecord, 0, len(list.Records))
	for _, s := range list.Records {
		studyRecords = append(studyRecords, studyRecord{
			ID:              s.Record.ID,
			Name:            s.Record.Name.String(),
			StudiedOn:       s.Record.StudiedOn.Time().Format(time.DateOnly),
			DurationMinutes: s.Record.Duration.Minutes(),
			CategoryName:    s.CategoryName.String(),
			Memo:            s.Record.Memo.String(),
		})
	}

	return inertia.Render("StudyRecords/Index", inertia.Props{
		"studyRecords": pagination.New(studyRecords, list.Total, page),
	})
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "学習記録の登録"})

	list, err := services.From(r).ListCategories.Execute(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	categories := make([]category, 0, len(list))
	for _, c := range list {
		categories = append(categories, category{ID: c.ID, Name: c.Name.String()})
	}

	return inertia.Render("StudyRecords/Create", inertia.Props{
		"categories": categories,
		"today":      domain.TodayInJapan(date.Now(r)).Format(time.DateOnly),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreStudyRecord]()
	if err != nil {
		return web.Fail(err)
	}

	var memo string
	if form.Memo != nil {
		memo = *form.Memo
	}
	err = services.From(r).CreateStudyRecord.Execute(r, usecase.CreateStudyRecordInput{
		UserID:          models.CurrentUser(r).ID,
		CategoryID:      form.CategoryID,
		Name:            form.Name,
		StudiedOn:       form.StudiedOn.In(time.UTC),
		DurationMinutes: form.DurationMinutes,
		Memo:            memo,
	})
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Invalid("category_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("study-records.index")
}
