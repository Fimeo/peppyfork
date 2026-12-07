package guests

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// Form books a drop-in or a trial session for an existing account (UserID) or a new one, and
// always needs a phone number to reach the person...
type Form struct {
	Kind        string `json:"kind"`
	UserID      *int64 `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email" transform:"lowercase"`
	Phone       string `json:"phone"`
	SendWelcome bool   `json:"send_welcome"`
	PriceCents  int64  `json:"price_cents"`
	Paid        bool   `json:"paid"`
	Method      string `json:"method"`
	Force       bool   `json:"force"`
}

func (f *Form) Rules() validation.Rules {
	newAccount := f.UserID == nil
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("dropin", "trial")),
		rule.Field(&f.UserID, rule.Exists("users", "id")),
		rule.Field(&f.FirstName, rule.When(newAccount, rule.Required), rule.Max(80)),
		rule.Field(&f.LastName, rule.When(newAccount, rule.Required), rule.Max(80)),
		rule.Field(&f.Email, rule.When(newAccount, rule.Required, rule.Unique("users", "email")), rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^[+0-9 ().-]{6,30}$`)),
		rule.Field(&f.PriceCents, rule.Min(0)),
		rule.Field(&f.Method, rule.In("card", "cash", "transfer", "online", "free", "check")),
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

	var booking models.Booking
	err = db.Transaction(r, func(ctx context.Context) error {
		member, err := account(ctx, form)
		if err != nil {
			return err
		}
		booking, err = actions.AddGuest(ctx, class, member, actions.Guest{
			Kind: form.Kind, PriceCents: form.PriceCents, Paid: form.Paid, Method: form.Method,
		}, form.Force)
		return err
	})
	label := "Drop-in"
	if form.Kind == "trial" {
		label = "Séance d'essai"
	}
	return support.Outcome(r, err, label+" ajouté(e) : "+booking.GuestName)
}

// account finds the person's account and keeps their phone number, or creates the account...
func account(ctx context.Context, form Form) (models.User, error) {
	if form.UserID == nil {
		return actions.CreateAccount(ctx, models.User{
			FirstName: form.FirstName, LastName: form.LastName, Email: form.Email, Phone: form.Phone,
			Source: map[string]string{"dropin": "Drop-in", "trial": "Séance d'essai"}[form.Kind],
		}, form.SendWelcome)
	}
	member, err := model.Find[models.User](ctx, *form.UserID)
	if err != nil || member.Phone == form.Phone {
		return member, err
	}
	return member, model.Update(ctx, &member, db.Values{"phone": form.Phone})
}
