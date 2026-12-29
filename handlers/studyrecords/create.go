package studyrecords

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/domain"
)

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "学習記録の登録"})

	categories, err := categoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("StudyRecords/Create", inertia.Props{
		"categories": categories,
		"today":      domain.TodayInJapan(date.Now(r)).Format(time.DateOnly),
	})
}
