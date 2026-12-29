package studyrecords

import (
	"errors"
	"time"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StudyRecordForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).CreateStudyRecord.Execute(r, usecase.CreateStudyRecordInput{
		UserID:          models.CurrentUser(r).ID,
		CategoryID:      form.CategoryID,
		Name:            form.Name,
		StudiedOn:       form.StudiedOn.In(time.UTC),
		DurationMinutes: form.DurationMinutes,
		Memo:            form.memo(),
	})
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Invalid("category_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("study-records.index")
}
