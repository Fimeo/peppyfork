package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func billOnTheFirst(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := model.Query[models.BoxSettings]().Update(client.Context(), db.Values{"billing_anchor": models.AnchorFirstOfMonth}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func subscribe(client *laraveltest.Client, member models.User, offer models.Offer, start, method string) models.Subscription {
	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(offer.ID)}, "start_date": {start}, "payment_method": {method}, "price_cents": {"10000"},
	})
	sub, _ := model.Query[models.Subscription]().WhereEq("user_id", member.ID).First(client.Context())
	return sub
}

func billOn(t *testing.T, client *laraveltest.Client, day string) int {
	t.Helper()
	d, _ := date.Parse(day)
	client.TravelTo(d.In(paris()).Add(6 * time.Hour))
	created, err := actions.BillMemberships(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func TestAMembershipBilledOnTheFirstPaysItsFirstMonthProRata(t *testing.T) {
	client, _ := newBox(t)
	billOnTheFirst(t, client)
	member := client.Create(factories.User)
	offer := client.Create(factories.Offer)

	sub := subscribe(client, member, offer, "2027-04-21", "sepa")

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "billing_anchor": models.AnchorFirstOfMonth})
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "amount_cents": 3333,
		"due_date": "2027-04-21", "label": "Illimité · du 21 au 30 avril (prorata)"})
	if n := billOn(t, client, "2027-04-30"); n != 0 {
		t.Fatalf("billed %d memberships before the 1st", n)
	}
	if n := billOn(t, client, "2027-05-01"); n != 1 {
		t.Fatalf("billed %d memberships on the 1st, want 1", n)
	}
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "amount_cents": 10000, "due_date": "2027-05-01"})
	if n := billOn(t, client, "2027-05-21"); n != 0 {
		t.Fatalf("billed %d memberships on the anniversary", n)
	}
}

func TestAMembershipStartingOnTheFirstPaysAFullMonth(t *testing.T) {
	client, _ := newBox(t)
	billOnTheFirst(t, client)
	member := client.Create(factories.User)

	sub := subscribe(client, member, client.Create(factories.Offer), "2027-05-01", "transfer")

	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "amount_cents": 10000, "label": "Illimité"})
}

func TestChangingTheSettingKeepsTheDueDayOfRunningMemberships(t *testing.T) {
	client, _ := newBox(t)
	start, _ := date.Parse("2027-01-15")
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.StartDate = start }))
	billOnTheFirst(t, client)

	if n := billOn(t, client, "2027-03-01"); n != 0 {
		t.Fatalf("billed %d memberships on the 1st", n)
	}
	if n := billOn(t, client, "2027-03-15"); n != 1 {
		t.Fatalf("billed %d memberships on their anniversary, want 1", n)
	}
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "due_date": "2027-03-15"})
}

func TestAnOnlineMembershipBilledOnTheFirstAsksTheProviderToProRate(t *testing.T) {
	client, _ := newBox(t)
	billOnTheFirst(t, client)
	provider := withStripe(client)
	client.TravelTo(time.Date(2027, 4, 21, 10, 0, 0, 0, paris()))
	member := client.Create(factories.User)

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(client.Create(factories.Offer).ID)}, "start_date": {"2027-04-21"},
		"payment_method": {"online"}, "send_link": {"true"},
	})

	first := time.Date(2027, 5, 1, 0, 0, 0, 0, paris()).Unix()
	provider.AssertSent(sentTo("/v1/checkout/sessions", "subscription_data[billing_cycle_anchor]", fmt.Sprint(first)))
	provider.AssertSent(sentTo("/v1/checkout/sessions", "subscription_data[proration_behavior]", "create_prorations"))
}
