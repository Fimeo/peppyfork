package subscriptioncancellations

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	EndDate         date.Date `json:"end_date"`
	BreakCommitment bool      `json:"break_commitment"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EndDate, rule.Required))
}

func Store(r *web.Request) *web.Response {
	sub, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.CancelSubscription(r, sub, form.EndDate, form.BreakCommitment), "Résiliation enregistrée au "+form.EndDate.Format("02/01/2006"))
}
