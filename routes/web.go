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
		route.Delete("/logout", sessions.Destroy).Name("logout")

		route.Prefix("/categories").Name("categories.").Group(func(route *routing.Router) {
			route.Get("/", categories.Index).Name("index")
			route.Get("/create", categories.Create).Name("create")
			route.Post("/", categories.Store).Name("store")
			route.Get("/{category}/edit", categories.Edit).Name("edit")
			route.Put("/{category}", categories.Update).Name("update")
			route.Delete("/{category}", categories.Destroy).Name("destroy")
		})

		route.Prefix("/study-records").Name("study-records.").Group(func(route *routing.Router) {
			route.Get("/", studyrecords.Index).Name("index")
			route.Get("/create", studyrecords.Create).Name("create")
			route.Post("/", studyrecords.Store).Name("store")
			route.Get("/{study_record}/edit", studyrecords.Edit).Name("edit")
			route.Put("/{study_record}", studyrecords.Update).Name("update")
			route.Delete("/{study_record}", studyrecords.Destroy).Name("destroy")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
