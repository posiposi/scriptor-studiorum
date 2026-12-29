package studyrecords

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/domain"
	"app/models"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	id, ok := studyRecordID(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	err := services.From(r).DeleteStudyRecord.Execute(r, models.CurrentUser(r).ID, id)
	if errors.Is(err, domain.ErrStudyRecordNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("study-records.index")
}
