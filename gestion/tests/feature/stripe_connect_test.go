package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// withPlatform makes the installation a Stripe Connect platform, whose boxes connect their own
// accounts.
func withPlatform(client *laraveltest.Client, answers ...func(*httpclienttest.Fake) *httpclienttest.Fake) *httpclienttest.Fake {
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_platform", WebhookSecret: "whsec_test", Currency: "eur", Connect: true}
	fake := httpclienttest.New(client)
	for _, answer := range answers {
		fake = answer(fake)
	}
	return fake.Respond("api.stripe.com/*", httpclienttest.JSON(map[string]string{"id": "obj_fake"}))
}

// connect gives the client's box a Stripe account, ready or still checked by Stripe.
func connect(t *testing.T, client *laraveltest.Client, account string, ready bool) {
	t.Helper()
	box, err := models.FreshBox(client.Context())
	if err == nil {
		_, err = db.Table("box_settings").WhereEq("id", box.ID).
			Update(client.Context(), db.Values{"stripe_account_id": account, "stripe_charges_enabled": ready})
	}
	if err == nil {
		err = models.ForgetBox(client.Context())
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheOwnerConnectsTheBoxsOwnStripeAccount(t *testing.T) {
	client, _ := newBox(t)
	stripe := withPlatform(client, func(f *httpclienttest.Fake) *httpclienttest.Fake {
		return f.Respond("api.stripe.com/v1/accounts/acct_box", httpclienttest.JSON(map[string]any{"id": "acct_box", "charges_enabled": true})).
			Respond("api.stripe.com/v1/accounts", httpclienttest.JSON(map[string]string{"id": "acct_box"})).
			Respond("api.stripe.com/v1/account_links", httpclienttest.JSON(map[string]string{"url": "https://connect.stripe.com/setup/acct_box"}))
	})
	if actions.Payments(client.Context()).Enabled() {
		t.Fatal("a box without its own account takes online payments")
	}
	client.Get("/parametres/facturation").AssertOK().AssertProp("paymentAccount.needed", true).AssertProp("paymentAccount.connected", false)

	client.Post("/parametres/paiement-en-ligne", url.Values{}).AssertRedirect("https://connect.stripe.com/setup/acct_box")
	stripe.AssertSent(sentTo("/v1/accounts", "type", "standard"))
	client.AssertDatabaseHas("box_settings", db.Values{"stripe_account_id": "acct_box", "stripe_charges_enabled": false})

	client.Get("/parametres/paiement-en-ligne").AssertRedirect("/parametres/facturation")
	client.AssertDatabaseHas("box_settings", db.Values{"stripe_account_id": "acct_box", "stripe_charges_enabled": true})
	if !actions.Payments(client.Context()).Enabled() {
		t.Fatal("the connected account does not take payments")
	}
}

func TestOnlyTheOwnerConnectsTheStripeAccount(t *testing.T) {
	client, _ := newBox(t)
	stripe := withPlatform(client)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).From("/parametres/facturation").Post("/parametres/paiement-en-ligne", url.Values{}).AssertRedirectBack()
	stripe.AssertNothingSent()
	client.AssertDatabaseMissing("box_settings", db.Values{"stripe_account_id": "obj_fake"})
}

func TestTheAppCallsStripeForTheBoxsOwnAccount(t *testing.T) {
	client, _ := newBox(t)
	stripe := withPlatform(client)
	connect(t, client, "acct_docks", true)
	sub := stripeSubscription(client, nil)
	last := date.Today(client.Context()).AddDays(20)

	client.Post(fmt.Sprintf("/abonnements/%d/resiliation", sub.ID), url.Values{"end_date": {last.Format("2006-01-02")}})

	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Stripe-Account", "acct_docks") && req.Method == "POST"
	})
	stripe.AssertNotSent(func(req *httpclienttest.Request) bool { return !req.HasHeader("Stripe-Account", "acct_docks") })
}

func TestAnAccountStripeStillChecksTakesNoPayment(t *testing.T) {
	client, _ := newBox(t)
	withPlatform(client)
	connect(t, client, "acct_docks", false)

	if actions.Payments(client.Context()).Enabled() {
		t.Fatal("an account Stripe has not validated takes payments")
	}
}

func TestAConnectedAccountsEventReachesItsOwnBox(t *testing.T) {
	first, lyon, _ := twoBoxes(t)
	withPlatform(first)
	connect(t, lyon, "acct_lyon", true)
	sub := stripeSubscription(lyon, nil)
	event := map[string]any{"id": "evt_1", "type": "invoice.paid", "account": "acct_lyon", "data": map[string]any{"object": map[string]any{
		"id": "in_1", "amount_paid": 4900, "metadata": map[string]string{"subscription_id": fmt.Sprint(sub.ID)},
	}}}

	stripeWebhook(first.NewBrowser(), "whsec_test", event)

	lyon.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "status": "paid", "amount_cents": 4900, "provider_ref": "in_1"})
	first.AssertDatabaseEmpty("payments")
}

func TestStripeTellsWhenAnAccountTakesPayments(t *testing.T) {
	first, lyon, _ := twoBoxes(t)
	withPlatform(first)
	connect(t, lyon, "acct_lyon", false)

	stripeWebhook(first.NewBrowser(), "whsec_test", map[string]any{"id": "evt_2", "type": "account.updated", "account": "acct_lyon",
		"data": map[string]any{"object": map[string]any{"id": "acct_lyon", "charges_enabled": true}}})
	stripeWebhook(first.NewBrowser(), "whsec_test", map[string]any{"id": "evt_3", "type": "invoice.paid", "account": "acct_unknown",
		"data": map[string]any{"object": map[string]any{"id": "in_9", "amount_paid": 100}}})

	tests.InBox(first, 0).AssertDatabaseHas("box_settings", db.Values{"stripe_account_id": "acct_lyon", "stripe_charges_enabled": true})
	if !actions.Payments(lyon.Context()).Enabled() {
		t.Fatal("lyon's account was not opened to payments")
	}
}
