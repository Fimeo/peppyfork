package memberemails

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
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Max(150)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.RequireTemplate(r, "message")
	if err == nil {
		err = actions.Notify(r, "message", member, map[string]string{"sujet": form.Subject, "message": form.Message})
	}
	return support.Outcome(r, err, "E-mail envoyé à "+member.FirstName)
}
