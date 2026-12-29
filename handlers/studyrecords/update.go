package studyrecords

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
	"app/usecase"
)

func Update(r *web.Request) *web.Response {
	id, ok := studyRecordID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[StudyRecordForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = services.From(r).UpdateStudyRecord.Execute(r, usecase.UpdateStudyRecordInput{
		ID:              id,
		UserID:          models.CurrentUser(r).ID,
		CategoryID:      form.CategoryID,
		Name:            form.Name,
		StudiedOn:       form.StudiedOn.In(time.UTC),
		DurationMinutes: form.DurationMinutes,
		Memo:            form.memo(),
	})
	if errors.Is(err, domain.ErrStudyRecordNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, domain.ErrCategoryNotFound) {
		return web.Invalid("category_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("study-records.index")
}
