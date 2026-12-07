package emailtemplates

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Enabled bool   `json:"enabled"`
	Reset   bool   `json:"reset"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

func Update(r *web.Request) *web.Response {
	tpl, err := model.FromRoute[models.EmailTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Reset {
		if d, ok := actions.DefaultTemplateFor(tpl.Key); ok {
			form.Subject, form.Body = d.Subject, d.Body
		}
	}
	return support.Outcome(r, model.Update(r, &tpl, db.Values{"subject": form.Subject, "body": form.Body, "enabled": form.Enabled}), "Modèle enregistré")
}
