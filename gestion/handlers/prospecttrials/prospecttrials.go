// Package prospecttrials books a prospect's trial session from the prospects page.
package prospecttrials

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
	ClassID int64 `json:"class_id"`
	Force   bool  `json:"force"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ClassID, rule.Required, rule.Exists("classes", "id")))
}

func Store(r *web.Request) *web.Response {
	prospect, err := model.FromRoute[models.Prospect](r, "prospect")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	class, err := model.Find[models.Class](r, form.ClassID)
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.BookTrial(r, &prospect, class, form.Force)
	return support.Outcome(r, err, "Séance d'essai réservée pour "+prospect.Name())
}
