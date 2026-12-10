package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
)

var onlineOffer = factories.PackOffer.State(func(_ *factory.Faker, o *models.Offer) { o.SoldOnline = true })

func promoCode(t *testing.T, client *laraveltest.Client, change func(*models.PromoCode)) models.PromoCode {
	t.Helper()
	promo := models.PromoCode{Code: "BIENVENUE", DiscountKind: models.DiscountPercent, DiscountValue: 20,
		OfferIDs: db.NewJSON([]int64{}), Active: true}
	if change != nil {
		change(&promo)
	}
	if err := model.Create(client.Context(), &promo); err != nil {
		t.Fatal(err)
	}
	return promo
}

// paymentPage is where a purchase sent the member: the provider's page, or the signed demo page.
func paymentPage(t *testing.T, res *webtest.Response) string {
	t.Helper()
	sent := res
	if len(res.Redirects) > 0 {
		sent = res.Redirects[0]
	}
	link, err := url.Parse(sent.Header.Get("Location"))
	if err != nil || link.Path == "" {
		t.Fatalf("no payment page in %q", sent.Header.Get("Location"))
	}
	return link.RequestURI()
}

func buy(client *laraveltest.Client, member models.User, values url.Values) *webtest.Response {
	return client.ActingAs(&member).Post("/espace/achats", values)
}

func TestAMemberBuysAFormulaOnlineAndItStartsOncePaid(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	member := client.Create(factories.User)

	page := paymentPage(t, buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}}))
	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": member.ID, "offer_id": offer.ID, "status": models.Pending})

	client.Post(page, url.Values{}).AssertRedirect("/paiement-merci")

	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": member.ID, "offer_id": offer.ID, "status": models.Active})
	client.AssertDatabaseHas("payments", db.Values{"user_id": member.ID, "amount_cents": 18000, "status": "paid"})
}

func TestAFormulaNotSoldOnlineCannotBeBought(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.PackOffer)
	member := client.Create(factories.User)

	buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}})

	client.AssertDatabaseCount("subscriptions", 0)
}

func TestAMemberBuysADropInBookedOncePaid(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Exec(client.Context(), "update box_settings set dropin_price_cents = 2000"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	member := client.Create(factories.User)

	page := paymentPage(t, buy(client, member, url.Values{"kind": {"dropin"}, "class_id": {fmt.Sprint(class.ID)}}))
	client.AssertDatabaseHas("payments", db.Values{"user_id": member.ID, "class_id": class.ID, "amount_cents": 2000, "status": "pending"})
	client.AssertDatabaseCount("bookings", 0)

	client.Post(page, url.Values{}).AssertRedirect("/paiement-merci")
	client.Post(page, url.Values{})

	booking := bookingOf(t, client, class.ID, member.ID)
	if booking.Kind != "dropin" || booking.Status != models.Booked || !booking.Paid {
		t.Fatalf("booking is %+v, want a paid drop-in", booking)
	}
	client.AssertDatabaseCount("bookings", 1)
	client.AssertDatabaseHas("payments", db.Values{"class_id": class.ID, "status": "paid", "booking_id": booking.ID})
}

func TestADropInIsNotSoldForAFullClass(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.StartingIn(30*time.Hour), factories.Capacity(1)))
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(client.Create(factories.Subscription).UserID)}})
	member := client.Create(factories.User)

	buy(client, member, url.Values{"kind": {"dropin"}, "class_id": {fmt.Sprint(class.ID)}})

	client.AssertDatabaseMissing("payments", db.Values{"user_id": member.ID})
}

func TestTheTrialSessionIsSoldOnlyOnce(t *testing.T) {
	client, _ := newBox(t)
	first := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	second := client.Create(factories.Class.State(factories.StartingIn(54 * time.Hour)))
	member := client.Create(factories.User)

	// The box's trial is free by default: it is booked at once...
	buy(client, member, url.Values{"kind": {"trial"}, "class_id": {fmt.Sprint(first.ID)}})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": first.ID, "user_id": member.ID, "kind": "trial"})

	buy(client, member, url.Values{"kind": {"trial"}, "class_id": {fmt.Sprint(second.ID)}})

	client.AssertDatabaseMissing("bookings", db.Values{"class_id": second.ID, "user_id": member.ID})
	client.ActingAs(&member).Get("/espace/formules").AssertOK().AssertInertia("MySpace/Shop").AssertProp("can_trial", false)
}

func TestAPromoCodeTakesItsDiscountOffTheFirstPayment(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	member := client.Create(factories.User)
	promo := promoCode(t, client, nil)

	client.ActingAs(&member).Get("/espace/formules?code=bienvenue").AssertOK().
		AssertProp("items.0.quote.discount_cents", float64(3600)).AssertProp("items.0.quote.total_cents", float64(14400))

	page := paymentPage(t, buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}, "code": {"bienvenue"}}))
	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": member.ID, "promo_code_id": promo.ID, "discount_cents": 3600})
	client.Post(page, url.Values{})

	client.AssertDatabaseHas("payments", db.Values{"user_id": member.ID, "amount_cents": 14400, "status": "paid"})
}

// assertRefused checks that buying offer with code was turned down, with no subscription opened.
func assertRefused(t *testing.T, client *laraveltest.Client, member models.User, offer models.Offer, code string) {
	t.Helper()
	before, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}, "code": {code}})
	after, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("code %s was accepted", code)
	}
}

func TestAnExpiredPromoCodeIsRefused(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	member := client.Create(factories.User)
	promoCode(t, client, func(p *models.PromoCode) { p.EndsOn = new(date.Today(client.Context()).AddDays(-1)) })

	assertRefused(t, client, member, offer, "BIENVENUE")
}

func TestAnExhaustedPromoCodeIsRefused(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	promo := promoCode(t, client, func(p *models.PromoCode) { p.MaxUses = new(int64(1)) })
	client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.PromoCodeID = &promo.ID }))

	assertRefused(t, client, client.Create(factories.User), offer, "BIENVENUE")
}

func TestAPromoCodeIsUsedOncePerMember(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	promo := promoCode(t, client, func(p *models.PromoCode) { p.OncePerMember = true })
	used := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.PromoCodeID = &promo.ID }))
	member, _ := model.Find[models.User](client.Context(), used.UserID)

	assertRefused(t, client, member, offer, "BIENVENUE")
	paymentPage(t, buy(client, client.Create(factories.User), url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}, "code": {"BIENVENUE"}}))
}

func TestAPromoCodeRestrictedToOtherFormulasIsRefused(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	other := client.Create(factories.Offer)
	promoCode(t, client, func(p *models.PromoCode) { p.OfferIDs = db.NewJSON([]int64{other.ID}) })

	assertRefused(t, client, client.Create(factories.User), offer, "BIENVENUE")
}

func TestAPromoCodeFollowsTheNewVersionOfItsFormula(t *testing.T) {
	client, _ := newBox(t)
	old := client.Create(onlineOffer)
	promoCode(t, client, func(p *models.PromoCode) { p.OfferIDs = db.NewJSON([]int64{old.ID}) })
	version := client.Create(onlineOffer)
	if err := model.Update(client.Context(), &old, db.Values{"active": false, "replaced_by_id": version.ID}); err != nil {
		t.Fatal(err)
	}
	member := client.Create(factories.User)

	paymentPage(t, buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(version.ID)}, "code": {"BIENVENUE"}}))
}

func TestAFirstSubscriptionPromoCodeIsRefusedToFormerMembers(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(onlineOffer)
	promoCode(t, client, func(p *models.PromoCode) { p.FirstSubscriptionOnly = true })
	former := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.Status = models.Expired }))
	member, _ := model.Find[models.User](client.Context(), former.UserID)

	assertRefused(t, client, member, offer, "BIENVENUE")
	paymentPage(t, buy(client, client.Create(factories.User), url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}, "code": {"BIENVENUE"}}))
}

func TestTheDeskAppliesAPromoCodeWhenSubscribingSomeone(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer)
	member := client.Create(factories.User)
	promo := promoCode(t, client, func(p *models.PromoCode) { p.DiscountKind, p.DiscountValue = models.DiscountAmount, 1000 })

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(offer.ID)}, "start_date": {"2026-12-01"}, "payment_method": {"card"},
		"paid_now": {"true"}, "promo_code": {"bienvenue"},
	})

	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": member.ID, "promo_code_id": promo.ID, "discount_cents": 1000, "price_cents": 8900})
	client.AssertDatabaseHas("payments", db.Values{"user_id": member.ID, "amount_cents": 7900, "status": "paid"})
}

func TestTheDeskIsToldWhyAPromoCodeDoesNotApply(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer)
	member := client.Create(factories.User)
	promoCode(t, client, func(p *models.PromoCode) { p.Active = false })

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(offer.ID)}, "start_date": {"2026-12-01"}, "payment_method": {"card"}, "promo_code": {"BIENVENUE"},
	})

	client.AssertDatabaseCount("subscriptions", 0)
}

func TestManagersCreatePromoCodes(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer)

	client.PostJSON("/formules/codes-promo", map[string]any{
		"code": "rentree25", "discount_kind": "amount", "discount_value": 2500, "max_uses": 30,
		"offer_ids": []int64{offer.ID}, "once_per_member": true, "active": true,
	}).AssertValid()

	client.AssertDatabaseHas("promo_codes", db.Values{"code": "RENTREE25", "discount_value": 2500, "max_uses": 30, "active": true})
	client.Get("/formules/codes-promo").AssertOK().AssertInertia("Offers/PromoCodes")
}

func withStripeCheckout(client *laraveltest.Client) *httpclienttest.Fake {
	fake := withStripe(client, func(f *httpclienttest.Fake) *httpclienttest.Fake {
		return f.Respond("api.stripe.com/v1/checkout/sessions", httpclienttest.JSON(map[string]string{"url": "https://checkout.stripe.com/c/pay/cs_1"}))
	})
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test", Currency: "eur"}
	return fake
}

func TestStripeTakesThePromoCodeOffTheFirstPaymentOnly(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripeCheckout(client)
	offer := client.Create(onlineOffer)
	promoCode(t, client, nil)

	buy(client, client.Create(factories.User), url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}, "code": {"BIENVENUE"}}).
		AssertRedirect("https://checkout.stripe.com/c/pay/cs_1")

	stripe.AssertSent(sentTo("/v1/coupons", "amount_off", "3600"))
	stripe.AssertSent(sentTo("/v1/coupons", "duration", "once"))
	stripe.AssertSent(sentTo("/v1/checkout/sessions", "discounts[0][coupon]", "obj_fake"))
}

func TestADropInPaidOnStripeIsBooked(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripeCheckout(client)
	if _, err := db.Exec(client.Context(), "update box_settings set dropin_price_cents = 2000"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	member := client.Create(factories.User)

	buy(client, member, url.Values{"kind": {"dropin"}, "class_id": {fmt.Sprint(class.ID)}}).AssertRedirect("https://checkout.stripe.com/c/pay/cs_1")
	payment, err := model.Query[models.Payment]().WhereEq("class_id", class.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stripe.AssertSent(sentTo("/v1/checkout/sessions", "payment_intent_data[metadata][payment_id]", fmt.Sprint(payment.ID)))

	stripeWebhook(client, "whsec_test", paymentIntentEvent("succeeded", payment))

	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "kind": "dropin", "paid": true})
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "paid", "provider": "stripe"})
}

func TestCoachesCannotManagePromoCodes(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)

	client.ActingAs(&coach).Post("/formules/codes-promo", url.Values{"code": {"GRATUIT"}, "discount_kind": {"percent"}, "discount_value": {"100"}})

	client.AssertDatabaseCount("promo_codes", 0)
}

func TestTheTrialIsOnlyForNewcomers(t *testing.T) {
	client, _ := newBox(t)
	trial := client.Create(onlineOffer.State(func(_ *factory.Faker, o *models.Offer) { o.Name, o.Kind = "Essai", models.Trial }))
	newcomer := client.Create(factories.User)
	sub := client.Create(factories.Subscription)
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&newcomer).Get("/espace/formules").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("can_trial", true).Has("items.0.offer")
	})
	client.ActingAs(&member).Get("/espace/formules").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("can_trial", false).Count("items", 0)
	})
	buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(trial.ID)}}).
		AssertFlash("error", "Tu as déjà profité de l'essai : choisis un drop-in ou une formule")
}

func TestABoxCanOfferSeveralTrialsPerPerson(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Table("box_settings").Update(client.Context(), db.Values{"trials_per_person": 2}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	classes := []models.Class{
		client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour))),
		client.Create(factories.Class.State(factories.StartingIn(54 * time.Hour))),
		client.Create(factories.Class.State(factories.StartingIn(78 * time.Hour))),
	}
	member := client.Create(factories.User)

	for _, c := range classes {
		buy(client, member, url.Values{"kind": {"trial"}, "class_id": {fmt.Sprint(c.ID)}})
	}
	client.AssertDatabaseCount("bookings", 2)
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": classes[2].ID})
}
