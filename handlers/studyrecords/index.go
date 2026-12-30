package studyrecords

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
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

	categories, err := categoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StudyRecords/Index", inertia.Props{
		"studyRecords": pagination.New(studyRecords, list.Total, page),
		"categories":   categories,
		"today":        domain.TodayInJapan(date.Now(r)).Format(time.DateOnly),
	})
}
