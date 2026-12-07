package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
)

func stripeWebhook(client *laraveltest.Client, secret string, event map[string]any) *laraveltest.Client {
	payload, _ := json.Marshal(event)
	ts := fmt.Sprint(client.Now().Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + string(payload)))
	signed := client.WithHeader("Stripe-Signature", "t="+ts+",v1="+hex.EncodeToString(mac.Sum(nil)))
	signed.PostBody("/webhooks/stripe", "application/json", payload)
	return signed
}

func TestAStripeInvoicePaidRecordsTheMonthOnTheMembership(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := stripeSubscription(client, nil)
	event := map[string]any{"id": "evt_1", "type": "invoice.paid", "data": map[string]any{"object": map[string]any{
		"id": "in_1", "amount_paid": 4900, "metadata": map[string]string{"subscription_id": fmt.Sprint(sub.ID)},
	}}}

	stripeWebhook(client, "whsec_test", event)
	stripeWebhook(client, "whsec_test", event)

	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "status": "paid", "amount_cents": 4900,
		"provider": "stripe", "provider_ref": "in_1", "method": models.PayOnline})
	client.AssertDatabaseCount("payments", 1)
}

func TestAWebhookWithABadSignatureChangesNothing(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", WebhookSecret: "whsec_test"}
	sub := stripeSubscription(client, nil)

	stripeWebhook(client, "whsec_other", map[string]any{"id": "evt_1", "type": "invoice.paid", "data": map[string]any{
		"object": map[string]any{"id": "in_1", "amount_paid": 4900, "metadata": map[string]string{"subscription_id": fmt.Sprint(sub.ID)}},
	}})

	client.AssertDatabaseEmpty("payments")
}

// houseProvider is a payment solution of the box's own: the app only knows it through billing.Provider.
type houseProvider struct{ billing.Offline }

func (houseProvider) Name() string  { return "maison" }
func (houseProvider) Label() string { return "Encaissement maison" }
func (houseProvider) Enabled() bool { return true }

func (houseProvider) ParseWebhook(payload []byte, header http.Header, _ time.Time) (billing.Event, error) {
	if header.Get("X-House-Token") != "secret" {
		return billing.Event{}, errors.New("jeton invalide")
	}
	var in struct {
		Subscription int64  `json:"subscription"`
		Ref          string `json:"ref"`
		Amount       int64  `json:"amount"`
	}
	err := json.Unmarshal(payload, &in)
	return billing.Event{ID: in.Ref, Kind: billing.InvoicePaid, Type: "paid", SubscriptionID: in.Subscription,
		Reference: in.Ref, AmountCents: in.Amount}, err
}

func TestAnotherProviderPlugsInWithoutTouchingTheApp(t *testing.T) {
	client, _ := newBox(t)
	services.From(client.Context()).Payments = houseProvider{}
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.PaymentMethod, s.PaymentProvider, s.Status = models.PayOnline, "maison", models.PastDue
	}))
	payload, _ := json.Marshal(map[string]any{"subscription": sub.ID, "ref": "M-42", "amount": 5500})

	client.PostBody("/webhooks/stripe", "application/json", payload).AssertNotFound()
	client.PostBody("/webhooks/maison", "application/json", payload).AssertStatus(http.StatusBadRequest)
	client.WithHeader("X-House-Token", "secret").PostBody("/webhooks/maison", "application/json", payload).AssertOK()

	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "status": "paid", "provider": "maison", "provider_ref": "M-42"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active})
}
