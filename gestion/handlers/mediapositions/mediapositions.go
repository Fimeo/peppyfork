// Package mediapositions lets the team arrange the photos of a class or a WOD.
package mediapositions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Position int `json:"position"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Position, rule.Min(0)))
}

func Update(r *web.Request) *web.Response {
	id, _ := r.PathInt("media")
	m, err := actions.TeamMedia(models.CurrentUser(r)).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.MoveMedia(r, m, form.Position), "Ordre des photos enregistré")
}
