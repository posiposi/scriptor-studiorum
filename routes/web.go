package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/categories"
	"app/handlers/dashboard"
	"app/handlers/sessions"
	"app/handlers/studyrecords"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Get("/categories", categories.Index).Name("categories.index")
		route.Get("/categories/create", categories.Create).Name("categories.create")
		route.Post("/categories", categories.Store).Name("categories.store")
		route.Get("/categories/{category}/edit", categories.Edit).Name("categories.edit")
		route.Put("/categories/{category}", categories.Update).Name("categories.update")
		route.Delete("/categories/{category}", categories.Destroy).Name("categories.destroy")
		route.Get("/study-records", studyrecords.Index).Name("study-records.index")
		route.Get("/study-records/create", studyrecords.Create).Name("study-records.create")
		route.Post("/study-records", studyrecords.Store).Name("study-records.store")
		route.Get("/study-records/{study_record}/edit", studyrecords.Edit).Name("study-records.edit")
		route.Put("/study-records/{study_record}", studyrecords.Update).Name("study-records.update")
		route.Delete("/study-records/{study_record}", studyrecords.Destroy).Name("study-records.destroy")
		route.Delete("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
