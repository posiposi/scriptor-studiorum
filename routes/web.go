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
		route.Get("/study-records", studyrecords.Index).Name("study-records.index")
		route.Get("/study-records/create", studyrecords.Create).Name("study-records.create")
		route.Post("/study-records", studyrecords.Store).Name("study-records.store")
		route.Delete("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
