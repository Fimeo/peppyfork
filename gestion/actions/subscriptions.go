package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/billing"
	"app/models"
	"app/services"
)

type NewSubscription struct {
	Offer         models.Offer
	StartDate     date.Date
	PaymentMethod string
	PriceCents    *int64
	PaidNow       bool
	Notes         string
}

// Subscribe gives a member a formula: its dates, sessions and first payment. A Stripe payment
// stays pending until the member pays the checkout link...
func Subscribe(ctx context.Context, member models.User, in NewSubscription) (models.Subscription, error) {
	offer := in.Offer
	sub := models.Subscription{
		UserID:        member.ID,
		OfferID:       offer.ID,
		Status:        models.Active,
		StartDate:     in.StartDate,
		PriceCents:    offer.PriceCents,
		PaymentMethod: in.PaymentMethod,
		SessionsLeft:  offer.SessionsCount,
		Notes:         in.Notes,
	}
	if in.PriceCents != nil {
		sub.PriceCents = *in.PriceCents
	}
	if offer.ValidityDays != nil {
		sub.EndDate = new(in.StartDate.AddDays(int(*offer.ValidityDays) - 1))
	}
	if offer.CommitmentMonths > 0 {
		sub.CommitmentUntil = new(in.StartDate.AddMonths(int(offer.CommitmentMonths)).AddDays(-1))
	}
	if in.PaymentMethod == "stripe" && !in.PaidNow {
		sub.Status = models.Pending
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		sub.Offer = &offer
		sub.User = &member
		if err := model.Create(ctx, &sub); err != nil {
			return err
		}
		amount := sub.PriceCents + offer.RegistrationFeeCents
		if amount == 0 {
			return nil
		}
		payment := models.Payment{
			UserID: &member.ID, SubscriptionID: &sub.ID, AmountCents: amount, Status: "pending",
			Method: in.PaymentMethod, Label: offer.Name, DueDate: &in.StartDate,
		}
		if offer.RegistrationFeeCents > 0 {
			payment.Label += " + frais d'inscription"
		}
		if in.PaidNow {
			payment.Status = "paid"
			payment.PaidAt = new(date.Now(ctx))
		}
		return model.Create(ctx, &payment)
	})

	return sub, err
}

// CheckoutLink creates (or reuses) the member's Stripe customer and a payment page for the
// subscription, then emails the link...
func CheckoutLink(ctx context.Context, sub models.Subscription, sendEmail bool) (string, error) {
	stripe := services.From(ctx).Stripe
	member, err := model.Find[models.User](ctx, sub.UserID)
	if err != nil {
		return "", err
	}
	offer, err := model.Find[models.Offer](ctx, sub.OfferID)
	if err != nil {
		return "", err
	}

	link := ""
	if !stripe.Enabled() {
		// The demo page acts on a subscription without logging in: only a signed link opens it...
		link, err = urls.TemporarySignedRoute(ctx, "demo-payment", 7*24*time.Hour, "subscription", sub.ID)
		if err != nil {
			return "", err
		}
	} else {
		customerID, err := EnsureStripeCustomer(ctx, &member)
		if err != nil {
			return "", err
		}
		fee := int64(0)
		if sub.Status == models.Pending {
			fee = offer.RegistrationFeeCents
		}
		link, err = stripe.CheckoutURL(ctx, billing.Checkout{
			CustomerID:     customerID,
			SubscriptionID: sub.ID,
			Label:          offer.Name,
			AmountCents:    sub.PriceCents,
			Recurring:      offer.IsRecurring(),
			SetupFeeCents:  fee,
			SuccessURL:     appURL(ctx, "/paiement-merci"),
			CancelURL:      appURL(ctx, "/paiement-merci?annule=1"),
		})
		if err != nil {
			return "", err
		}
	}
	if err := model.Update(ctx, &sub, db.Values{"stripe_checkout_url": link}); err != nil {
		return "", err
	}
	if sendEmail {
		err = Notify(ctx, "payment_link", member, map[string]string{
			"formule": offer.Name, "montant": Euros(sub.PriceCents), "lien": link,
		})
	}
	return link, err
}

func EnsureStripeCustomer(ctx context.Context, member *models.User) (string, error) {
	if member.StripeCustomerID != "" {
		return member.StripeCustomerID, nil
	}
	id, err := services.From(ctx).Stripe.CreateCustomer(ctx, billing.Customer{
		Email: member.Email, Name: member.Name(), Phone: member.Phone,
		Address: member.Address, Zip: member.Zip, City: member.City,
	}, member.ID)
	if err != nil {
		return "", err
	}
	return id, model.Update(ctx, member, db.Values{"stripe_customer_id": id})
}

// SaveIBAN stores the member's IBAN encrypted, and registers it with Stripe as a SEPA mandate
// when Stripe is configured...
func SaveIBAN(ctx context.Context, member models.User, iban, bic, holder, ip, agent string) error {
	values := db.Values{
		"iban":            iban,
		"iban_last4":      iban[len(iban)-4:],
		"bic":             bic,
		"iban_holder":     holder,
		"sepa_mandate_at": date.Now(ctx),
	}
	stripe := services.From(ctx).Stripe
	if stripe.Enabled() {
		customerID, err := EnsureStripeCustomer(ctx, &member)
		if err != nil {
			return err
		}
		if _, err := stripe.AttachSEPA(ctx, billing.Mandate{
			CustomerID: customerID, IBAN: iban, Holder: holder, Email: member.Email, IP: ip, UserAgent: agent,
		}); err != nil {
			return err
		}
	}
	return model.Update(ctx, &member, values)
}

func PauseSubscription(ctx context.Context, sub models.Subscription, from, until date.Date) error {
	if until.Before(from) {
		return refuse("La fin de la pause doit suivre son début")
	}
	values := db.Values{"paused_from": from, "paused_until": until, "status": models.Paused}
	if sub.EndDate != nil {
		values["end_date"] = sub.EndDate.AddDays(from.DaysUntil(until) + 1)
	}
	return model.Update(ctx, &sub, values)
}

func ResumeSubscription(ctx context.Context, sub models.Subscription) error {
	return model.Update(ctx, &sub, db.Values{"status": models.Active, "paused_from": nil, "paused_until": nil})
}

// CancelSubscription ends a subscription on endDate, and stops the Stripe billing if any...
func CancelSubscription(ctx context.Context, sub models.Subscription, endDate date.Date) error {
	if sub.StripeSubscriptionID != "" && services.From(ctx).Stripe.Enabled() {
		if err := services.From(ctx).Stripe.CancelSubscription(ctx, sub.StripeSubscriptionID); err != nil {
			return err
		}
	}
	status := models.Ended
	if endDate.After(date.Today(ctx)) {
		status = sub.Status
	}
	return model.Update(ctx, &sub, db.Values{"status": status, "end_date": endDate, "cancelled_at": date.Now(ctx)})
}

// ExpireSubscriptions closes the subscriptions whose end date has passed, and warns the members
// whose subscription ends in a week...
func ExpireSubscriptions(ctx context.Context) error {
	today := date.Today(ctx)
	expired, err := model.Query[models.Subscription]().
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue, models.Paused}).
		WhereNotNull("end_date").WhereLt("end_date", today).
		Update(ctx, db.Values{"status": models.Expired})
	if err != nil {
		return err
	}
	resumed, err := model.Query[models.Subscription]().WhereEq("status", models.Paused).WhereLt("paused_until", today).
		Update(ctx, db.Values{"status": models.Active, "paused_from": nil, "paused_until": nil})
	if err != nil {
		return err
	}

	ending, err := model.Query[models.Subscription]().With("user", "offer").
		WhereEq("status", models.Active).WhereEq("end_date", today.AddDays(7)).Get(ctx)
	if err != nil {
		return err
	}
	for _, sub := range ending {
		if err := Notify(ctx, "subscription_expiring", *sub.User, map[string]string{
			"formule": sub.Offer.Name, "fin": FrenchDate(sub.EndDate.In(paris())),
		}); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "Subscriptions brought up to date.", "expired", expired, "resumed", resumed, "warned", len(ending))
	return nil
}

// BillMemberships adds the month's pending payment of each membership paid outside Stripe
// (SEPA file, transfer, cash) on its anniversary day...
func BillMemberships(ctx context.Context) (int, error) {
	today := date.Today(ctx)
	subs, err := model.Query[models.Subscription]().With("offer").
		WhereEq("status", models.Active).WhereNotIn("payment_method", []string{"stripe"}).
		WhereLe("start_date", today).Get(ctx)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, sub := range subs {
		if sub.Offer == nil || !sub.Offer.IsRecurring() || sub.PriceCents == 0 {
			continue
		}
		if !billingDay(sub.StartDate, today) || sub.StartDate == today {
			continue
		}
		label := fmt.Sprintf("%s · %s %d", sub.Offer.Name, frenchMonths[today.In(paris()).Month()], today.In(paris()).Year())
		exists, err := model.Query[models.Payment]().WhereEq("subscription_id", sub.ID).WhereEq("due_date", today).Exists(ctx)
		if err != nil {
			return created, err
		}
		if exists {
			continue
		}
		payment := models.Payment{
			UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: sub.PriceCents,
			Status: "pending", Method: sub.PaymentMethod, Label: label, DueDate: &today,
		}
		if err := model.Create(ctx, &payment); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

func Euros(cents int64) string {
	s := fmt.Sprintf("%d,%02d €", cents/100, cents%100)
	if cents%100 == 0 {
		s = fmt.Sprintf("%d €", cents/100)
	}
	return s
}

var parisLoc, _ = time.LoadLocation("Europe/Paris")

func paris() *time.Location { return parisLoc }

// billingDay tells whether today is a subscription's monthly due day: the day it started, or the
// month's last day when the month is too short for it (a subscription from the 31st pays on the 30th
// of April and the 28th of February)...
func billingDay(start, today date.Date) bool {
	t := today.In(time.UTC)
	last := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return min(start.In(time.UTC).Day(), last) == t.Day()
}
