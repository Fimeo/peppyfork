// Package team guards the back office by role: the whole team, or only the box's managers.
package team

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Staff lets in owners, admins and coaches...
type Staff struct{}

func (Staff) Handle(r *web.Request, next web.Next) *web.Response {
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
