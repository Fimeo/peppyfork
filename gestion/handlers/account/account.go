package account

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Account", inertia.Props{"me": models.CurrentUser(r)})
}
