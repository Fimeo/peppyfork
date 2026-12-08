// Package noshowwaivers lets the team lift what a member's absence cost them: the session, the
// fee still unpaid, the suspension of their bookings...
package noshowwaivers

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Reason string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	noShow, err := model.FromRoute[models.NoShow](r, "absence")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.WaiveNoShow(r, noShow, form.Reason), "Pénalité levée")
}
