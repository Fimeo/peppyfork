package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
)

func checkoutEvent(sub models.Subscription, stripeSub string) map[string]any {
	return map[string]any{"id": "evt_checkout", "type": "checkout.session.completed", "data": map[string]any{"object": map[string]any{
		"id": "cs_1", "subscription": stripeSub, "amount_total": 8900, "metadata": map[string]string{"subscription_id": fmt.Sprint(sub.ID)},
	}}}
}

func invoiceEvent(kind string, sub models.Subscription, amount int64) map[string]any {
	return map[string]any{"id": "evt_" + kind, "type": "invoice." + kind, "data": map[string]any{"object": map[string]any{
		"id": "in_1", "amount_paid": amount, "amount_due": amount, "metadata": map[string]string{"subscription_id": fmt.Sprint(sub.ID)},
	}}}
}

func TestAReplayedCheckoutDoesNotBringBackACancelledSubscription(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.Status, s.PaymentMethod, s.PaymentProvider, s.ProviderSubRef = models.Ended, models.PayOnline, "stripe", "sub_123"
	}))

	stripeWebhook(client, "whsec_test", checkoutEvent(sub, "sub_123"))

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Ended})
}

func TestAMembershipPaidOnlineIsNoLongerBilledByTheBox(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := client.Create(factories.Subscription)

	stripeWebhook(client, "whsec_test", checkoutEvent(sub, "sub_9"))

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active,
		"payment_method": models.PayOnline, "provider_subscription_ref": "sub_9"})
}

func TestALateInvoiceFailureDoesNotUndoAPaidMonth(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := stripeSubscription(client, nil)

	stripeWebhook(client, "whsec_test", invoiceEvent("paid", sub, 8900))
	stripeWebhook(client, "whsec_test", invoiceEvent("payment_failed", sub, 8900))

	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "provider_ref": "in_1", "status": "paid"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active})
	client.AssertDatabaseMissing("sent_emails", db.Values{"template_key": "payment_failed"})
}

func TestAFailureReportedTwiceWarnsTheMemberOnce(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	withStripeWebhooks(client)
	sub := stripeSubscription(client, nil)
	refused := dueDebit(t, client, "pm_1")
	debit(t, client)

	stripeWebhook(client, "whsec_test", invoiceEvent("payment_failed", sub, 8900))
	stripeWebhook(client, "whsec_test", invoiceEvent("payment_failed", sub, 8900))
	stripeWebhook(client, "whsec_test", paymentIntentEvent("payment_failed", refused))
	stripeWebhook(client, "whsec_test", paymentIntentEvent("payment_failed", refused))

	for _, userID := range []int64{sub.UserID, *refused.UserID} {
		n, err := model.Query[models.SentEmail]().WhereEq("user_id", userID).WhereEq("template_key", "payment_failed").Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("member %d warned %d times, want once", userID, n)
		}
	}
}

func TestTheFirstMonthRecordsWhatTheProviderActuallyCharged(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := stripeSubscription(client, nil)
	first := models.Payment{UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: 3333, Status: "pending", Method: models.PayOnline, Label: "Illimité · du 21 au 30 avril (prorata)"}
	if err := model.Create(client.Context(), &first); err != nil {
		t.Fatal(err)
	}

	stripeWebhook(client, "whsec_test", invoiceEvent("paid", sub, 2967))

	client.AssertDatabaseHas("payments", db.Values{"id": first.ID, "status": "paid", "amount_cents": 2967, "provider_ref": "in_1"})
}

func TestPayingTheDemoLinkTwiceRecordsOnePayment(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(client.Create(factories.Offer).ID)}, "start_date": {"2026-12-01"}, "payment_method": {"online"}, "send_link": {"true"},
	})
	sub, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	link, _ := url.Parse(sub.CheckoutURL)
	client.Travel(time.Hour)
	client.Post(link.RequestURI(), url.Values{}).AssertRedirect("/paiement-merci")
	client.Travel(24 * time.Hour)
	client.Post(link.RequestURI(), url.Values{}).AssertRedirect("/paiement-merci")

	client.AssertDatabaseCount("payments", 1)
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "status": "paid"})
}
