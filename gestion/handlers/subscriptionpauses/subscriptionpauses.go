package subscriptionpauses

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
	From  date.Date `json:"from"`
	Until date.Date `json:"until"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required),
		rule.Field(&f.Until, rule.Required, rule.AfterOrEqual(&f.From)),
	)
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
	return support.Outcome(r, actions.PauseSubscription(r, sub, form.From, form.Until), "Abonnement mis en pause")
}

func Destroy(r *web.Request) *web.Response {
	sub, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.ResumeSubscription(r, sub), "Abonnement réactivé")
}
