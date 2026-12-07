// Package salecustomers changes who a sale belongs to: a member, or a walk-in customer named by
// the desk.
package salecustomers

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
	UserID       *int64 `json:"user_id"`
	CustomerName string `json:"customer_name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Exists("users", "id")),
		rule.Field(&f.CustomerName, rule.Max(120)),
	)
}

func Update(r *web.Request) *web.Response {
	sale, err := model.FromRoute[models.Sale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.AssignSale(r, sale, form.UserID, form.CustomerName), "Client de la vente mis à jour")
}
