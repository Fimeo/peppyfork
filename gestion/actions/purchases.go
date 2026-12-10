package actions

import (
	"cmp"
	"context"
	"errors"
	"go.laravel.com/config"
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

// Quote is what a member pays today for a formula: its first charge (a month, pro rata when the
// box bills on the 1st), the registration fee of a first formula, and the promo code's discount.
type Quote struct {
	FirstCents    int64  `json:"first_cents"`
	FeeCents      int64  `json:"fee_cents"`
	DiscountCents int64  `json:"discount_cents"`
	TotalCents    int64  `json:"total_cents"`
	Code          string `json:"code,omitempty"`
}

// QuoteOffer prices offer for member today, with the promo code typed if any...
func QuoteOffer(ctx context.Context, member models.User, offer models.Offer, promo *models.PromoCode) (Quote, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return Quote{}, err
	}
	today := date.TodayIn(ctx, box.Location())
	q := Quote{FirstCents: offer.PriceCents}
	if offer.IsRecurring() && box.BillingAnchor == models.AnchorFirstOfMonth && today.Day != 1 {
		q.FirstCents = prorata(offer.PriceCents, today)
	}
	subscribed, err := HasSubscribed(ctx, member.ID)
	if err != nil {
		return q, err
	}
	if !subscribed {
		q.FeeCents = offer.RegistrationFeeCents
	}
	if promo != nil {
		q.DiscountCents, q.Code = promo.Discount(q.FirstCents), promo.Code
	}
	q.TotalCents = q.FirstCents - q.DiscountCents + q.FeeCents
	return q, nil
}

// BuyOffer opens the formula a member buys in their space, pending until they pay it on the
// payment page, and returns that page. A one-off formula left with nothing to pay starts at once,
// with no page...
func BuyOffer(ctx context.Context, member models.User, offer models.Offer, code string) (string, error) {
	if !offer.Active || !offer.SoldOnline {
		return "", refuse("Cette formule ne se vend pas en ligne : passe à l'accueil")
	}
	if offer.Kind == models.Trial {
		if ok, err := CanTry(ctx, member.ID); err != nil || !ok {
			return "", cmp.Or(err, errNoTrialLeft)
		}
	}
	var promo *models.PromoCode
	if code != "" {
		found, err := PromoFor(ctx, code, member, offer)
		if err != nil {
			return "", err
		}
		promo = &found
	}
	quote, err := QuoteOffer(ctx, member, offer, promo)
	if err != nil {
		return "", err
	}
	today, err := boxToday(ctx)
	if err != nil {
		return "", err
	}
	in := NewSubscription{Offer: offer, StartDate: today, PaymentMethod: models.PayOnline,
		RegistrationFeeCents: &quote.FeeCents, Promo: promo, Notes: "Achetée en ligne"}
	free := quote.TotalCents == 0 && !offer.IsRecurring()
	if free {
		in.PaymentMethod, in.PaidNow = "free", true
	}

	var sub models.Subscription
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// A checkout started earlier and left unpaid gives way to this one...
		if _, err := model.Query[models.Payment]().WhereEq("status", "pending").
			WhereRaw(`subscription_id in (select id from subscriptions where user_id = ? and offer_id = ?
				and status = 'pending' and provider_subscription_ref = '')`, member.ID, offer.ID).
			Update(ctx, db.Values{"status": "cancelled"}); err != nil {
			return err
		}
		if _, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).WhereEq("offer_id", offer.ID).
			WhereEq("status", models.Pending).WhereEq("provider_subscription_ref", "").
			Update(ctx, db.Values{"status": models.Ended, "cancelled_at": date.Now(ctx)}); err != nil {
			return err
		}
		var err error
		sub, err = Subscribe(ctx, member, in)
		return err
	})
	if err != nil || free {
		return "", err
	}
	return CheckoutLink(ctx, sub, false)
}

var errNoTrialLeft = refuse("Tu as déjà profité de l'essai : choisis un drop-in ou une formule")

// CanTry tells whether the member may still take a trial: the box allows trials, they never had a
// formula other than a trial, and they took fewer trials than the box allows per person.
func CanTry(ctx context.Context, memberID int64) (bool, error) {
	box, err := models.Box(ctx)
	if err != nil || box.TrialsPerPerson <= 0 {
		return false, err
	}
	member, err := model.Query[models.Subscription]().WhereEq("user_id", memberID).WhereNe("status", models.Pending).
		WhereRaw("offer_id in (select id from offers where kind <> 'trial')").Exists(ctx)
	if err != nil || member {
		return false, err
	}
	booked, err := model.Query[models.Booking]().WhereEq("user_id", memberID).WhereEq("kind", "trial").
		WhereNe("status", models.Cancelled).Count(ctx)
	if err != nil {
		return false, err
	}
	bought, err := model.Query[models.Subscription]().WhereEq("user_id", memberID).WhereNe("status", models.Pending).
		WhereRaw("offer_id in (select id from offers where kind = 'trial')").Count(ctx)
	return int64(booked+bought) < box.TrialsPerPerson, err
}

// BuyClass sells a member a drop-in or their trial session on a class, at the box's price. The
// class is booked once the payment comes in (see bookPurchase); a free one is booked at once.
// It returns the payment page, empty when nothing is to pay...
func BuyClass(ctx context.Context, member models.User, class models.Class, kind string) (string, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return "", err
	}
	price, label := box.DropinPriceCents, "Drop-in"
	if kind == "trial" {
		price, label = box.TrialPriceCents, "Séance d'essai"
		ok, err := CanTry(ctx, member.ID)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", errNoTrialLeft
		}
	}
	if class.IsCancelled() {
		return "", ErrClassCancelled
	}
	if err := checkBookingWindow(ctx, class, box); err != nil {
		return "", err
	}
	if err := checkSuspension(ctx, member, true); err != nil {
		return "", err
	}
	if err := checkBan(ctx, member, box, true); err != nil {
		return "", err
	}
	taken, err := model.Query[models.Booking]().WhereEq("class_id", class.ID).WhereEq("user_id", member.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).Exists(ctx)
	if err != nil {
		return "", err
	}
	if taken {
		return "", ErrAlreadyBookedSelf
	}
	booked, err := bookedCount(ctx, class.ID)
	if err != nil {
		return "", err
	}
	if booked >= class.Capacity {
		return "", ErrClassFull
	}
	if kind == "dropin" {
		sub, err := subscriptionFor(ctx, member.ID, date.Of(class.StartsAt.In(box.Location())))
		if err != nil {
			return "", err
		}
		if sub != nil {
			return "", refuse("Ta formule couvre déjà ce cours : réserve-le depuis le planning")
		}
	}
	if price == 0 {
		_, err := bookGuest(ctx, class, member, Guest{Kind: kind, Paid: true, Method: "free"}, false)
		return "", err
	}

	today := date.TodayIn(ctx, box.Location())
	payment := models.Payment{
		UserID: &member.ID, ClassID: &class.ID, BookingKind: kind, AmountCents: price, Status: "pending",
		Method: models.PayOnline, DueDate: &today,
		Label: label + " · " + classVars(ctx, class, box)["cours"] + " du " + FrenchDate(class.StartsAt.In(box.Location())),
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// A purchase started earlier and left unpaid gives way to this one...
		unpaid := model.Query[models.Payment]().WhereEq("user_id", member.ID).WhereEq("status", "pending").WhereNull("booking_id")
		if kind == "trial" {
			unpaid = unpaid.WhereEq("booking_kind", "trial")
		} else {
			unpaid = unpaid.WhereEq("class_id", class.ID)
		}
		if _, err := unpaid.Update(ctx, db.Values{"status": "cancelled"}); err != nil {
			return err
		}
		return model.Create(ctx, &payment)
	})
	if err != nil {
		return "", err
	}
	return PaymentCheckoutLink(ctx, payment, member)
}

// PaymentCheckoutLink is the payment page of a single payment of the box: the provider's, or the
// signed demo page without one...
func PaymentCheckoutLink(ctx context.Context, payment models.Payment, member models.User) (string, error) {
	provider := services.From(ctx).Payments
	if !provider.Enabled() {
		if !DemoPayments(ctx) {
			return "", errNoOnlinePayment
		}
		return urls.TemporarySignedRoute(ctx, "demo-charge", 24*time.Hour, "payment", payment.ID)
	}
	customer, err := EnsureCustomer(ctx, &member)
	if err != nil {
		return "", err
	}
	return provider.CheckoutURL(ctx, billing.Checkout{
		CustomerRef: customer,
		PaymentID:   payment.ID,
		Label:       payment.Label,
		AmountCents: payment.AmountCents,
		SuccessURL:  appURL(ctx, "/paiement-merci"),
		CancelURL:   appURL(ctx, "/paiement-merci?annule=1"),
	})
}

// bookPurchase books the class a member has just paid online. Having paid, they get in even if
// the class filled up since. A class cancelled meanwhile, or a member already in it, leaves the
// payment to the desk (a refund or another class)...
func bookPurchase(ctx context.Context, payment models.Payment) error {
	if payment.ClassID == nil || payment.BookingID != nil || payment.UserID == nil {
		return nil
	}
	class, err := model.Query[models.Class]().With("class_type").Find(ctx, *payment.ClassID)
	if err != nil {
		return err
	}
	member, err := model.Find[models.User](ctx, *payment.UserID)
	if err != nil {
		return err
	}
	booking, err := bookGuest(ctx, class, member, Guest{Kind: payment.BookingKind, PriceCents: payment.AmountCents,
		Paid: true, Method: models.PayOnline}, true)
	if _, refused := errors.AsType[Refusal](err); refused {
		slog.WarnContext(ctx, "Class paid online could not be booked.", "payment_id", payment.ID, "class_id", class.ID, "reason", err.Error())
		return nil
	}
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &payment, db.Values{"booking_id": booking.ID}); err != nil {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	return Notify(ctx, "booking_confirmed", member, classVars(ctx, class, box))
}

// errNoOnlinePayment refuses an online payment while the box has no payment provider...
var errNoOnlinePayment = refuse("Le paiement en ligne n'est pas configuré pour la box : passe à l'accueil")

// DemoPayments tells whether the signed demo payment page stands in for a payment provider: only
// outside production, so a box without a provider never lets members mark their own purchases paid.
func DemoPayments(ctx context.Context) bool {
	return !services.From(ctx).Payments.Enabled() && config.From(ctx).App.Env != config.Production
}
