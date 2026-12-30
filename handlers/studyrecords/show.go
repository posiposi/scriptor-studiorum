package studyrecords

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
)

type editableStudyRecord struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	StudiedOn       string    `json:"studied_on"`
	DurationMinutes int       `json:"duration_minutes"`
	CategoryID      uuid.UUID `json:"category_id"`
	Memo            string    `json:"memo"`
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "学習記録の編集"})

	id, ok := studyRecordID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	record, err := services.From(r).GetStudyRecord.Execute(r, models.CurrentUser(r).ID, id)
	if errors.Is(err, domain.ErrStudyRecordNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	categories, err := categoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StudyRecords/Show", inertia.Props{
		"studyRecord": editableStudyRecord{
			ID:              record.ID,
			Name:            record.Name.String(),
			StudiedOn:       record.StudiedOn.Time().Format(time.DateOnly),
			DurationMinutes: record.Duration.Minutes(),
			CategoryID:      record.CategoryID,
			Memo:            record.Memo.String(),
		},
		"categories": categories,
		"today":      domain.TodayInJapan(date.Now(r)).Format(time.DateOnly),
	})
}
