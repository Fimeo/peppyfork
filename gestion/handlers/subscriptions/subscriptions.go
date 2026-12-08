package subscriptions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type NewForm struct {
	OfferID       int64     `json:"offer_id"`
	StartDate     date.Date `json:"start_date"`
	PaymentMethod string    `json:"payment_method"`
	PriceCents    *int64    `json:"price_cents"`
	// RegistrationFeeCents is left out to charge the formula's fee.
	RegistrationFeeCents *int64 `json:"registration_fee_cents"`
	PaidNow              bool   `json:"paid_now"`
	SendLink             bool   `json:"send_link"`
	Notes                string `json:"notes"`
	PromoCode            string `json:"promo_code"`
}

func (f *NewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OfferID, rule.Required, rule.Exists("offers", "id")),
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("sepa", "online", "card", "cash", "transfer", "check", "free")),
		rule.Field(&f.PriceCents, rule.Min(0)),
		rule.Field(&f.RegistrationFeeCents, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.PromoCode, rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	member, err := model.FromRoute[models.User](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewForm]()
	if err != nil {
		return web.Fail(err)
	}
	offer, err := model.Find[models.Offer](r, form.OfferID)
	if err != nil {
		return web.Fail(err)
	}
	var promo *models.PromoCode
	if form.PromoCode != "" {
		found, err := actions.PromoFor(r, form.PromoCode, member, offer)
		if err != nil {
			return support.Outcome(r, err, "")
		}
		promo = &found
	}
	sub, err := actions.Subscribe(r, member, actions.NewSubscription{Offer: offer, StartDate: form.StartDate,
		PaymentMethod: form.PaymentMethod, PriceCents: form.PriceCents, RegistrationFeeCents: form.RegistrationFeeCents,
		PaidNow: form.PaidNow, Notes: form.Notes, Promo: promo})
	if err == nil && form.PaymentMethod == models.PayOnline && form.SendLink {
		_, err = actions.CheckoutLink(r, sub, true)
		return support.Outcome(r, err, "Formule ajoutée, lien de paiement envoyé")
	}
	return support.Outcome(r, err, "Formule "+offer.Name+" ajoutée")
}

type Form struct {
	PriceCents      int64      `json:"price_cents"`
	EndDate         *date.Date `json:"end_date"`
	CommitmentUntil *date.Date `json:"commitment_until"`
	SessionsLeft    *int64     `json:"sessions_left"`
	PaymentMethod   string     `json:"payment_method"`
	Notes           string     `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PriceCents, rule.Required, rule.Min(0)),
		rule.Field(&f.SessionsLeft, rule.Min(0)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("sepa", "online", "card", "cash", "transfer", "check", "free")),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	sub, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	// The provider charges the price it was given until told to stop: changing it here would only change the page...
	billed := sub.ProviderSubRef != "" && sub.Status != models.Ended && sub.Status != models.Expired
	if billed && (form.PriceCents != sub.PriceCents || form.PaymentMethod != sub.PaymentMethod || !sameDay(form.EndDate, sub.EndDate)) {
		return support.Refuse(r, "Cet abonnement est prélevé chaque mois par le prestataire de paiement : son prix, son paiement et sa fin ne changent pas ici. Résilie-le, puis ajoute la formule voulue.")
	}
	return support.Outcome(r, model.Update(r, &sub, db.Values{"price_cents": form.PriceCents, "end_date": form.EndDate,
		"commitment_until": form.CommitmentUntil, "sessions_left": form.SessionsLeft, "payment_method": form.PaymentMethod,
		"notes": form.Notes}), "Abonnement modifié")
}

func sameDay(a, b *date.Date) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
