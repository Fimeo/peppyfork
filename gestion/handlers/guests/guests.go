package guests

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
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Email      string `json:"email" transform:"lowercase"`
	Phone      string `json:"phone"`
	PriceCents int64  `json:"price_cents"`
	Paid       bool   `json:"paid"`
	Method     string `json:"method"`
	Force      bool   `json:"force"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("dropin", "trial")),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.PriceCents, rule.Min(0)),
		rule.Field(&f.Method, rule.In("card", "cash", "transfer", "stripe", "free", "check")),
	)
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
	_, err = actions.AddGuest(r, class, actions.Guest{
		Kind: form.Kind, Name: form.Name, Email: form.Email, Phone: form.Phone,
		PriceCents: form.PriceCents, Paid: form.Paid, Method: form.Method,
	}, form.Force)
	label := "Drop-in"
	if form.Kind == "trial" {
		label = "Séance d'essai"
	}
	return support.Outcome(r, err, label+" ajouté(e) : "+form.Name)
}
