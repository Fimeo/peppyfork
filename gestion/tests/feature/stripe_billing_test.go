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

	"app/actions"
	"app/billing"
	"app/database/factories"
	"app/models"
	"app/services"
)

// withStripe turns Stripe on with a fake that answers every call...
func withStripe(client *laraveltest.Client, answers ...func(*httpclienttest.Fake) *httpclienttest.Fake) *httpclienttest.Fake {
	services.From(client.Context()).Payments = billing.Stripe{Key: "sk_test_fake", Currency: "eur"}
	fake := httpclienttest.New(client)
	for _, answer := range answers {
		fake = answer(fake)
	}
	return fake.Respond("api.stripe.com/*", httpclienttest.JSON(map[string]string{"id": "obj_fake"}))
}

func sentTo(path string, field, value string) func(*httpclienttest.Request) bool {
	return func(req *httpclienttest.Request) bool {
		if !strings.HasSuffix(req.URL, path) {
			return false
		}
		got, ok := req.Data()[field]
		return ok && fmt.Sprint(got) == value
	}
}

func stripeSubscription(client *laraveltest.Client, commitment *date.Date) models.Subscription {
	return client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.PaymentMethod, s.PaymentProvider, s.ProviderSubRef, s.CommitmentUntil = models.PayOnline, "stripe", "sub_123", commitment
	}))
}

func TestCancellingKeepsStripeChargingUntilTheLastDay(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	sub := stripeSubscription(client, nil)
	last := date.Today(client.Context()).AddDays(20)

	client.Post(fmt.Sprintf("/abonnements/%d/resiliation", sub.ID), url.Values{"end_date": {last.Format("2006-01-02")}})

	at := last.AddDays(1).In(paris()).Unix()
	stripe.AssertSent(sentTo("/v1/subscriptions/sub_123", "cancel_at", fmt.Sprint(at)))
	stripe.AssertNotSent(func(req *httpclienttest.Request) bool { return req.Method == "DELETE" })
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active, "end_date": last})
}

func TestEndingBeforeTheCommitmentNeedsTheManagersSay(t *testing.T) {
	client, _ := newBox(t)
	withStripe(client)
	commitment := date.Today(client.Context()).AddMonths(6)
	sub := stripeSubscription(client, &commitment)
	early := date.Today(client.Context()).AddDays(10).Format("2006-01-02")

	client.Post(fmt.Sprintf("/abonnements/%d/resiliation", sub.ID), url.Values{"end_date": {early}})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "end_date": nil})

	client.Post(fmt.Sprintf("/abonnements/%d/resiliation", sub.ID), url.Values{"end_date": {early}, "break_commitment": {"true"}})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "end_date": early})
}

func TestAPauseStopsTheStripeChargesAndResumingRestartsThem(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	sub := stripeSubscription(client, nil)
	today := date.Today(client.Context())

	client.Post(fmt.Sprintf("/abonnements/%d/pause", sub.ID), url.Values{
		"from": {today.Format("2006-01-02")}, "until": {today.AddDays(13).Format("2006-01-02")},
	})
	stripe.AssertSent(sentTo("/v1/subscriptions/sub_123", "pause_collection[resumes_at]", fmt.Sprint(today.AddDays(14).In(paris()).Unix())))

	client.Delete(fmt.Sprintf("/abonnements/%d/pause", sub.ID))
	stripe.AssertSent(sentTo("/v1/subscriptions/sub_123", "pause_collection", ""))
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active})
}

func TestAPauseStartingLaterReachesStripeOnItsFirstDay(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	sub := stripeSubscription(client, nil)
	from := date.Today(client.Context()).AddDays(3)

	client.Post(fmt.Sprintf("/abonnements/%d/pause", sub.ID), url.Values{
		"from": {from.Format("2006-01-02")}, "until": {from.AddDays(6).Format("2006-01-02")},
	})
	stripe.AssertNothingSent()

	client.TravelTo(from.In(paris()).Add(5 * time.Hour))
	if err := actions.ExpireSubscriptions(client.Context()); err != nil {
		t.Fatal(err)
	}
	stripe.AssertSentCount(1)
}
