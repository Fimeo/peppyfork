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
	// RegistrationFeeCents is the fee the desk chose to charge, nil for the formula's own.
	RegistrationFeeCents *int64
	PaidNow              bool
	Notes                string
	// Promo takes its discount off the first payment, the formula's part of it.
	Promo *models.PromoCode
}

// Subscribe gives a member a formula: its dates, sessions and first payment. An online payment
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
	sub.RegistrationFee = offer.RegistrationFeeCents
	if in.RegistrationFeeCents != nil {
		sub.RegistrationFee = *in.RegistrationFeeCents
	}
	if offer.ValidityDays != nil {
		sub.EndDate = new(in.StartDate.AddDays(int(*offer.ValidityDays) - 1))
	}
	if offer.CommitmentMonths > 0 {
		sub.CommitmentUntil = new(in.StartDate.AddMonths(int(offer.CommitmentMonths)).AddDays(-1))
	}
	if in.PaymentMethod == models.PayOnline && !in.PaidNow {
		sub.Status = models.Pending
	}
	firstMonth, label := sub.PriceCents, offer.Name
	if offer.IsRecurring() {
		box, err := models.Box(ctx)
		if err != nil {
			return sub, err
		}
		sub.BillingAnchor = box.BillingAnchor
		if sub.BillingAnchor == models.AnchorFirstOfMonth && in.StartDate.Day != 1 {
			firstMonth = prorata(sub.PriceCents, in.StartDate)
			label = fmt.Sprintf("%s · du %d au %d %s (prorata)", offer.Name, in.StartDate.Day,
				monthEnd(in.StartDate).Day, frenchMonths[in.StartDate.Month])
		}
	}

	if in.Promo != nil {
		sub.PromoCodeID = &in.Promo.ID
		sub.DiscountCents = in.Promo.Discount(firstMonth)
		label += " · code " + in.Promo.Code
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		sub.Offer = &offer
		sub.User = &member
		if err := model.Create(ctx, &sub); err != nil {
			return err
		}
		if err := convertProspects(ctx, member, offer); err != nil {
			return err
		}
		amount := firstMonth - sub.DiscountCents + sub.RegistrationFee
		if amount == 0 {
			return nil
		}
		payment := models.Payment{
			UserID: &member.ID, SubscriptionID: &sub.ID, AmountCents: amount, Status: "pending",
			Method: in.PaymentMethod, Label: label, DueDate: &in.StartDate,
		}
		if sub.RegistrationFee > 0 {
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

// CheckoutLink creates (or reuses) the member's customer at the payment provider and a payment
// page for the subscription, then emails the link...
func CheckoutLink(ctx context.Context, sub models.Subscription, sendEmail bool) (string, error) {
	provider := services.From(ctx).Payments
	// A second payment page would start a second monthly charge next to the running one...
	if _, billed := providerOf(ctx, sub); billed {
		return "", refuse("%s prélève déjà cet abonnement chaque mois : pas besoin d'un nouveau lien de paiement", provider.Label())
	}
	// A missed debit is collected at the desk: a payment page would move the member to online payment...
	if sub.PaymentMethod != models.PayOnline {
		return "", refuse("Cette formule ne se règle pas en ligne : un impayé s'encaisse à l'accueil (CB, espèces, chèque ou virement), sans changer son mode de paiement")
	}
	if sendEmail {
		if err := RequireTemplate(ctx, "payment_link"); err != nil {
			return "", err
		}
	}
	member, err := model.Find[models.User](ctx, sub.UserID)
	if err != nil {
		return "", err
	}
	offer, err := model.Find[models.Offer](ctx, sub.OfferID)
	if err != nil {
		return "", err
	}

	link := ""
	if !provider.Enabled() {
		if !DemoPayments(ctx) {
			return "", errNoOnlinePayment
		}
		// The demo page acts on a subscription without logging in: only a signed link opens it...
		link, err = urls.TemporarySignedRoute(ctx, "demo-payment", 7*24*time.Hour, "subscription", sub.ID)
		if err != nil {
			return "", err
		}
	} else {
		customer, err := EnsureCustomer(ctx, &member)
		if err != nil {
			return "", err
		}
		anchor, err := nextAnchor(ctx, sub)
		if err != nil {
			return "", err
		}
		fee, discount := int64(0), int64(0)
		if sub.Status == models.Pending {
			fee, discount = sub.RegistrationFee, sub.DiscountCents
		}
		link, err = provider.CheckoutURL(ctx, billing.Checkout{
			CustomerRef:    customer,
			SubscriptionID: sub.ID,
			Label:          offer.Name,
			AmountCents:    sub.PriceCents,
			Recurring:      offer.IsRecurring(),
			SetupFeeCents:  fee,
			DiscountCents:  discount,
			BillingAnchor:  anchor,
			SuccessURL:     appURL(ctx, "/paiement-merci"),
			CancelURL:      appURL(ctx, "/paiement-merci?annule=1"),
		})
		if err != nil {
			return "", err
		}
	}
	if err := model.Update(ctx, &sub, db.Values{"checkout_url": link, "payment_provider": provider.Name()}); err != nil {
		return "", err
	}
	if sendEmail {
		err = Notify(ctx, "payment_link", member, map[string]string{
			"formule": offer.Name, "montant": Euros(sub.PriceCents), "lien": link,
		})
	}
	return link, err
}

// EnsureCustomer returns the member's customer at the current payment provider, creating it the
// first time or after the box changed provider...
func EnsureCustomer(ctx context.Context, member *models.User) (string, error) {
	provider := services.From(ctx).Payments
	if member.PaymentCustomerRef != "" && member.PaymentProvider == provider.Name() {
		return member.PaymentCustomerRef, nil
	}
	ref, err := provider.CreateCustomer(ctx, billing.Customer{
		UserID: member.ID, Email: member.Email, Name: member.Name(), Phone: member.Phone,
		Address: member.Address, Zip: member.Zip, City: member.City,
	})
	if err != nil {
		return "", err
	}
	return ref, model.Update(ctx, member, db.Values{"payment_customer_ref": ref, "payment_provider": provider.Name(), "payment_mandate_ref": ""})
}

// SaveIBAN stores the member's IBAN encrypted, and registers it with the payment provider as a
// SEPA mandate, so the box's debits can go through it...
func SaveIBAN(ctx context.Context, member models.User, iban, bic, holder, ip, agent string) error {
	values := db.Values{
		"iban":            iban,
		"iban_last4":      iban[len(iban)-4:],
		"bic":             bic,
		"iban_holder":     holder,
		"sepa_mandate_at": date.Now(ctx),
	}
	provider := services.From(ctx).Payments
	if provider.Enabled() {
		customer, err := EnsureCustomer(ctx, &member)
		if err != nil {
			return err
		}
		mandate, err := provider.SaveMandate(ctx, billing.Mandate{
			CustomerRef: customer, IBAN: iban, Holder: holder, Email: member.Email, IP: ip, UserAgent: agent,
		})
		if err != nil {
			return err
		}
		values["payment_mandate_ref"] = mandate
	}
	return model.Update(ctx, &member, values)
}

// PauseSubscription stops a running subscription from from to until, pushing its end date back as
// much. A pause that starts later leaves the member training until then: the daily task starts it...
func PauseSubscription(ctx context.Context, sub models.Subscription, from, until date.Date) error {
	if until.Before(from) {
		return refuse("La fin de la pause doit suivre son début")
	}
	if sub.Status != models.Active && sub.Status != models.PastDue {
		return refuse("Seul un abonnement en cours peut être mis en pause")
	}
	if sub.PausedFrom != nil {
		return refuse("Une pause est déjà prévue du %s : annule-la d'abord", sub.PausedFrom.Format("02/01/2006"))
	}
	today, err := boxToday(ctx)
	if err != nil {
		return err
	}
	values := db.Values{"paused_from": from, "paused_until": until}
	if sub.EndDate != nil {
		values["end_date"] = sub.EndDate.AddDays(from.DaysUntil(until) + 1)
	}
	started := !from.After(today)
	if started {
		values["status"] = models.Paused
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &sub, values); err != nil {
			return err
		}
		if !started {
			return nil
		}
		return pauseProviderBilling(ctx, sub)
	})
}

// providerOf is the payment provider that bills sub every month, if one does...
func providerOf(ctx context.Context, sub models.Subscription) (billing.Provider, bool) {
	provider := services.From(ctx).Payments
	if sub.ProviderSubRef == "" || !provider.Enabled() || sub.PaymentProvider != provider.Name() {
		return nil, false
	}
	return provider, true
}

// pauseProviderBilling stops the provider's charges of a paused subscription until the day after
// its pause...
func pauseProviderBilling(ctx context.Context, sub models.Subscription) error {
	provider, ok := providerOf(ctx, sub)
	if !ok || sub.PausedUntil == nil {
		return nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	return provider.PauseSubscription(ctx, sub.ProviderSubRef, sub.PausedUntil.AddDays(1).In(box.Location()))
}

// ResumeSubscription ends a pause now, or cancels one that has not started, and takes back from the
// end date the pause days left unused...
func ResumeSubscription(ctx context.Context, sub models.Subscription) error {
	paused := sub.Status == models.Paused
	if !paused && sub.PausedFrom == nil {
		return refuse("Cet abonnement n'est pas en pause")
	}
	today, err := boxToday(ctx)
	if err != nil {
		return err
	}
	values := db.Values{"paused_from": nil, "paused_until": nil}
	if paused {
		values["status"] = models.Active
	}
	if sub.EndDate != nil && sub.PausedFrom != nil && sub.PausedUntil != nil {
		back := *sub.PausedFrom
		if today.After(back) {
			back = today
		}
		if !back.After(*sub.PausedUntil) {
			values["end_date"] = sub.EndDate.AddDays(-(back.DaysUntil(*sub.PausedUntil) + 1))
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &sub, values); err != nil {
			return err
		}
		provider, ok := providerOf(ctx, sub)
		if !ok || !paused {
			return nil
		}
		return provider.ResumeSubscription(ctx, sub.ProviderSubRef)
	})
}

// CancelSubscription ends a subscription after endDate, its last day. The provider keeps charging until
// then. Ending before the commitment takes breakCommitment, the manager's decision...
func CancelSubscription(ctx context.Context, sub models.Subscription, endDate date.Date, breakCommitment bool) error {
	if sub.CommitmentUntil != nil && endDate.Before(*sub.CommitmentUntil) && !breakCommitment {
		return refuse("Engagement jusqu'au %s : choisis une date de fin après, ou coche « Mettre fin à l'engagement »",
			sub.CommitmentUntil.Format("02/01/2006"))
	}
	today, err := boxToday(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		status := models.Ended
		if endDate.After(today) {
			status = sub.Status
		}
		if err := model.Update(ctx, &sub, db.Values{"status": status, "end_date": endDate, "cancelled_at": date.Now(ctx)}); err != nil {
			return err
		}
		provider, ok := providerOf(ctx, sub)
		if !ok {
			return nil
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		return provider.CancelSubscriptionAt(ctx, sub.ProviderSubRef, endDate.AddDays(1).In(box.Location()), date.Now(ctx))
	})
}

// ExpireSubscriptions closes the subscriptions whose end date has passed, and warns the members
// whose subscription ends in a week...
func ExpireSubscriptions(ctx context.Context) error {
	today, err := boxToday(ctx)
	if err != nil {
		return err
	}
	expired, err := model.Query[models.Subscription]().
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue, models.Paused}).
		WhereNotNull("end_date").WhereLt("end_date", today).
		Update(ctx, db.Values{"status": models.Expired})
	if err != nil {
		return err
	}
	starting, err := model.Query[models.Subscription]().WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue}).
		WhereLe("paused_from", today).WhereGe("paused_until", today).Get(ctx)
	if err != nil {
		return err
	}
	for _, sub := range starting {
		if err := model.Update(ctx, &sub, db.Values{"status": models.Paused}); err != nil {
			return err
		}
		if err := pauseProviderBilling(ctx, sub); err != nil {
			return err
		}
	}
	resumed, err := model.Query[models.Subscription]().WhereEq("status", models.Paused).WhereLt("paused_until", today).
		Update(ctx, db.Values{"status": models.Active, "paused_from": nil, "paused_until": nil})
	if err != nil {
		return err
	}

	ending, err := model.Query[models.Subscription]().With("user", "offer").
		WhereEq("status", models.Active).WhereEq("end_date", today.AddDays(7)).
		WhereRaw(`user_id in (select id from users where status = 'active')`).
		WhereRaw(`not exists (select 1 from sent_emails e where e.user_id = subscriptions.user_id
			and e.template_key = 'subscription_expiring' and e.created_at > ?)`, date.Now(ctx).AddDate(0, 0, -1)).Get(ctx)
	if err != nil {
		return err
	}
	for _, sub := range ending {
		if err := Notify(ctx, "subscription_expiring", *sub.User, map[string]string{
			"formule": sub.Offer.Name, "fin": FrenchDate(sub.EndDate.In(timeZone(ctx))),
		}); err != nil {
			return err
		}
	}
	slog.InfoContext(ctx, "Subscriptions brought up to date.", "expired", expired, "resumed", resumed, "warned", len(ending))
	return nil
}

// BillMemberships adds the month's pending payment of each membership not billed by the payment provider
// (SEPA file, transfer, cash) on its anniversary day. A month still unpaid does not stop the next ones...
func BillMemberships(ctx context.Context) (int, error) {
	today, err := boxToday(ctx)
	if err != nil {
		return 0, err
	}
	subs, err := model.Query[models.Subscription]().With("offer").
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue}).WhereNotIn("payment_method", []string{models.PayOnline}).
		WhereLe("start_date", today).Get(ctx)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, sub := range subs {
		if sub.Offer == nil || !sub.Offer.IsRecurring() || sub.PriceCents == 0 {
			continue
		}
		if !dueOn(sub, today) {
			continue
		}
		label := fmt.Sprintf("%s · %s %d", sub.Offer.Name, frenchMonths[today.In(timeZone(ctx)).Month()], today.In(timeZone(ctx)).Year())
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

// timeZone is the box's own time zone, where its days and months start.
func timeZone(ctx context.Context) *time.Location {
	if loc, err := boxLocation(ctx); err == nil {
		return loc
	}
	return time.UTC
}

// dueOn tells whether a running membership owes a month on today: never on its first day, which
// Subscribe billed already...
func dueOn(sub models.Subscription, today date.Date) bool {
	if !sub.StartDate.Before(today) {
		return false
	}
	if sub.BillingAnchor == models.AnchorFirstOfMonth {
		return today.Day == 1
	}
	return billingDay(sub.StartDate, today)
}

// prorata is the share of a month's price owed from start to the end of its month, to the cent.
func prorata(priceCents int64, start date.Date) int64 {
	days := int64(monthEnd(start).Day)
	owed := days - int64(start.Day) + 1
	return (priceCents*owed + days/2) / days
}

// boxToday is the day it is at the box, which the server's clock may not agree with around midnight...
func boxToday(ctx context.Context) (date.Date, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return date.Date{}, err
	}
	return date.TodayIn(ctx, box.Location()), nil
}

func monthEnd(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}.AddMonths(1).AddDays(-1)
}

// nextAnchor is the 1st of next month, from which the provider charges a membership anchored on
// the 1st (the days until then being charged pro rata), or nil to charge on the checkout's day...
func nextAnchor(ctx context.Context, sub models.Subscription) (*time.Time, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	today := date.TodayIn(ctx, box.Location())
	if sub.BillingAnchor != models.AnchorFirstOfMonth || today.Day == 1 {
		return nil, nil
	}
	first := date.Date{Year: today.Year, Month: today.Month, Day: 1}.AddMonths(1).In(box.Location())
	return &first, nil
}

// billingDay tells whether today is a subscription's monthly due day: the day it started, or the
// month's last day when the month is too short for it (a subscription from the 31st pays on the 30th
// of April and the 28th of February)...
func billingDay(start, today date.Date) bool {
	t := today.In(time.UTC)
	last := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return min(start.In(time.UTC).Day(), last) == t.Day()
}
