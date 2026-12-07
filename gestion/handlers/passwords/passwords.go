package passwords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Form struct {
	Current              string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Message(rule.Min(8), "Le mot de passe doit faire au moins 8 caractères."), rule.Max(200)),
		rule.Field(&f.PasswordConfirmation, rule.Required, rule.Message(rule.Same(&f.Password), "Les deux mots de passe ne correspondent pas.")),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	if !hash.Check(form.Current, me.Password) {
		return web.Invalid("current_password", "Mot de passe actuel incorrect.")
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, me, db.Values{"password": hashed}), "Mot de passe modifié")
}
