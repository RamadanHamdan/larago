package visits

import (
	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)


func Show(r *web.Request) *web.Response {
	return inertia.Render("Visits", inertia.Props{"visits": models.CurrentUser(r)})
}