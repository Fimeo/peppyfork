// Package paymentrefunds gives back part or all of a paid payment, with a credit note.
package paymentrefunds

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
	AmountCents int64  `json:"amount_cents"`
	Reason      string `json:"reason"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountCents, rule.Required, rule.Min(1)),
		rule.Field(&f.Reason, rule.Max(150)),
	)
}

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	note, err := actions.RefundPayment(r, payment, form.AmountCents, form.Reason)
	return support.Outcome(r, err, "Remboursement enregistré : avoir "+note.Number)
}
