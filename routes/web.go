package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/companies"
	"app/handlers/dashboard"
	"app/handlers/sessions"
	"app/handlers/users"
	"app/handlers/visits"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/users", users.Index).Name("users.index")
		route.Get("/users/create", users.Create).Name("users.create")
		route.Post("/users", users.Store).Name("users.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/visits", visits.Index).Name("visits.index")
		route.Get("/visits/create", visits.Create).Name("visits.create")
		route.Post("/visits", visits.Store).Name("visits.store")
		route.Get("/visits/{visit}/edit", visits.Edit).Name("visits.edit")
		route.Put("/visits/{visit}", visits.Update).Name("visits.update")
		route.Delete("/visits/{visit}", visits.Destroy).Name("visits.destroy")

		route.Get("/companies/lookup", companies.Lookup).Name("companies.lookup")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
