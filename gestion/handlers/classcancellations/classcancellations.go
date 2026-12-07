package classcancellations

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
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.CancelClass(r, class, form.Reason), "Cours annulé, les inscrits sont prévenus")
}
