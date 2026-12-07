package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
)

// dueDebit is a SEPA month due today, for a member whose IBAN was saved at Stripe.
func dueDebit(t *testing.T, client *laraveltest.Client, mandate string) models.Payment {
	t.Helper()
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.PaymentMethod = "sepa" }))
	if _, err := model.Query[models.User]().WhereEq("id", sub.UserID).Update(client.Context(), db.Values{
		"payment_provider": "stripe", "payment_customer_ref": "cus_1", "payment_mandate_ref": mandate,
	}); err != nil {
		t.Fatal(err)
	}
	today := date.Today(client.Context())
	payment := models.Payment{UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: 8900, Status: "pending",
		Method: "sepa", Label: "Illimité · décembre 2026", DueDate: &today}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	return payment
}

func debit(t *testing.T, client *laraveltest.Client) int {
	t.Helper()
	asked, err := actions.DebitDuePayments(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return asked
}

func withStripeWebhooks(client *laraveltest.Client) *httpclienttest.Fake {
	fake := withStripe(client, func(f *httpclienttest.Fake) *httpclienttest.Fake {
		return f.Respond("api.stripe.com/v1/payment_intents", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.JSON(map[string]string{"id": fmt.Sprint("pi_", req.Data()["metadata[payment_id]"])})
		}))
	})
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	return fake
}

func paymentIntentEvent(kind string, payment models.Payment) map[string]any {
	return map[string]any{"id": "evt_" + kind, "type": "payment_intent." + kind, "data": map[string]any{"object": map[string]any{
		"id": fmt.Sprint("pi_", payment.ID), "amount": payment.AmountCents, "metadata": map[string]string{"payment_id": fmt.Sprint(payment.ID)},
		"last_payment_error": map[string]string{"message": "Provision insuffisante"},
	}}}
}

func TestADueSEPAMonthIsDebitedOnceAtTheProvider(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripeWebhooks(client)
	payment := dueDebit(t, client, "pm_1")
	later := dueDebit(t, client, "pm_2")
	if _, err := model.Query[models.Payment]().WhereEq("id", later.ID).Update(client.Context(), db.Values{"due_date": "2099-01-01"}); err != nil {
		t.Fatal(err)
	}
	unsaved := dueDebit(t, client, "")

	if n := debit(t, client); n != 1 {
		t.Fatalf("asked %d debits, want 1", n)
	}
	if n := debit(t, client); n != 0 {
		t.Fatalf("asked %d debits again, want 0", n)
	}

	stripe.AssertSentCount(1)
	stripe.AssertSent(sentTo("/v1/payment_intents", "metadata[payment_id]", fmt.Sprint(payment.ID)))
	stripe.AssertSent(sentTo("/v1/payment_intents", "payment_method", "pm_1"))
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "pending", "provider": "stripe", "provider_ref": fmt.Sprint("pi_", payment.ID)})
	client.AssertDatabaseHas("payments", db.Values{"id": unsaved.ID, "provider_ref": ""})
}

func TestTheProviderReportsWhetherTheDebitWentThrough(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	withStripeWebhooks(client)
	paid, refused := dueDebit(t, client, "pm_1"), dueDebit(t, client, "pm_2")
	debit(t, client)

	stripeWebhook(client, "whsec_test", paymentIntentEvent("succeeded", paid))
	stripeWebhook(client, "whsec_test", paymentIntentEvent("payment_failed", refused))

	client.AssertDatabaseHas("payments", db.Values{"id": paid.ID, "status": "paid"})
	client.AssertDatabaseHas("payments", db.Values{"id": refused.ID, "status": "failed", "failure_reason": "Provision insuffisante"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": *refused.SubscriptionID, "status": models.PastDue})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": *refused.UserID, "template_key": "payment_failed"})
}

func TestADebitUnderWayIsNotSettledByHandAndARefusalCanBeDebitedAgain(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	stripe := withStripeWebhooks(client)
	payment := dueDebit(t, client, "pm_1")
	debit(t, client)

	client.Patch(fmt.Sprintf("/paiements/%d", payment.ID), url.Values{"status": {"paid"}}).
		AssertFlash("error", "Un prélèvement est en cours pour ce paiement : son résultat arrivera du prestataire de paiement")
	stripeWebhook(client, "whsec_test", paymentIntentEvent("payment_failed", payment))
	client.Travel(time.Minute)
	client.Patch(fmt.Sprintf("/paiements/%d", payment.ID), url.Values{"status": {"pending"}})
	debit(t, client)

	stripe.AssertSentCount(2)
	keys := map[string]bool{}
	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		if strings.HasSuffix(req.URL, "/v1/payment_intents") {
			keys[req.Header.Get("Idempotency-Key")] = true
		}
		return len(keys) == 2
	})
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "pending", "provider_ref": fmt.Sprint("pi_", payment.ID), "failure_reason": ""})

	stripeWebhook(client, "whsec_test", paymentIntentEvent("succeeded", payment))
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "paid"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": *payment.SubscriptionID, "status": models.Active})
}

func TestNothingIsDebitedWithoutAProvider(t *testing.T) {
	client, _ := newBox(t)
	payment := dueDebit(t, client, "pm_1")

	if n := debit(t, client); n != 0 {
		t.Fatalf("asked %d debits in the demo mode", n)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "provider_ref": ""})
}
