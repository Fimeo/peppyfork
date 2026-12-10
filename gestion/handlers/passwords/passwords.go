package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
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
	// UpdatePassword keeps this device signed in and logs out every other session and remember-me cookie.
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, models.RevokeAPITokens(r, me.ID), "Mot de passe modifié, tes autres sessions sont déconnectées")
}
