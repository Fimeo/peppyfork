package memberibans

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
	IBAN   string `json:"iban" transform:"uppercase"`
	BIC    string `json:"bic" transform:"uppercase"`
	Holder string `json:"holder"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IBAN, rule.Required, rule.Max(42)),
		rule.Field(&f.BIC, rule.Regex(`^[A-Z0-9]{8}([A-Z0-9]{3})?$`)),
		rule.Field(&f.Holder, rule.Required, rule.Max(120)),
	)
}

func Update(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	iban, ok := actions.NormalizeIBAN(form.IBAN)
	if !ok {
		return web.Invalid("iban", "Cet IBAN n'est pas valide (vérifie la clé de contrôle).")
	}
	err = actions.SaveIBAN(r, member, iban, form.BIC, form.Holder, r.IP(), r.UserAgent())
	return support.Outcome(r, err, "IBAN enregistré, mandat SEPA signé")
}
