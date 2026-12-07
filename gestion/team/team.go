// Package team guards the back office by role: the whole team, or only the box's managers.
package team

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Staff lets in owners, admins and coaches...
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.Role == models.Member && r.Method == http.MethodGet {
		return web.Redirect("/espace")
	}
	if err := auth.Authorize(r, models.WorkAtBox()); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

// Managers lets in owners and admins only...
type Managers struct{}

func (Managers) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageBox()); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

// Members lets in the box's members, to their own space; the team goes back to the back office...
type Members struct{}

func (Members) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user == nil || user.Role != models.Member {
		return web.Redirect("/")
	}
	return next(r)
}
