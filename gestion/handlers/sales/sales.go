package sales

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
)

type Form struct {
	Lines         []actions.CartLine `json:"lines"`
	UserID        *int64             `json:"user_id"`
	CustomerName  string             `json:"customer_name"`
	PaymentMethod string             `json:"payment_method"`
	Note          string             `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lines, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&f.UserID, rule.Exists("users", "id")),
		rule.Field(&f.CustomerName, rule.Max(120)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("card", "cash", "transfer", "check", "account")),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	sale, err := actions.Sell(r, actions.NewSale{Lines: form.Lines, UserID: form.UserID, CustomerName: form.CustomerName,
		PaymentMethod: form.PaymentMethod, Note: form.Note})
	return support.Outcome(r, err, "Vente enregistrée : "+actions.Euros(sale.TotalCents))
}
