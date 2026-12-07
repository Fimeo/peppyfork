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
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestAPauseStartingLaterLetsTheMemberTrainUntilItsFirstDay(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	from := date.Today(client.Context()).AddDays(3)

	client.Post(fmt.Sprintf("/abonnements/%d/pause", sub.ID), url.Values{
		"from": {from.Format("2006-01-02")}, "until": {from.AddDays(6).Format("2006-01-02")},
	})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active, "paused_from": from})

	client.TravelTo(from.In(paris()).Add(5 * time.Hour))
	if err := actions.ExpireSubscriptions(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Paused})
}

func TestResumingEarlyGivesBackOnlyTheDaysPaused(t *testing.T) {
	client, _ := newBox(t)
	today := date.Today(client.Context())
	end := today.AddDays(60)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.EndDate = &end }))

	client.Post(fmt.Sprintf("/abonnements/%d/pause", sub.ID), url.Values{
		"from": {today.Format("2006-01-02")}, "until": {today.AddDays(9).Format("2006-01-02")},
	})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Paused, "end_date": end.AddDays(10)})

	client.Travel(3 * 24 * time.Hour)
	client.Delete(fmt.Sprintf("/abonnements/%d/pause", sub.ID))

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active, "end_date": end.AddDays(3), "paused_from": nil})
}

func TestOnlyARunningSubscriptionCanBePaused(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.Status, s.PaymentMethod = models.Pending, models.PayOnline
	}))
	today := date.Today(client.Context())

	client.Post(fmt.Sprintf("/abonnements/%d/pause", sub.ID), url.Values{
		"from": {today.Format("2006-01-02")}, "until": {today.AddDays(9).Format("2006-01-02")},
	}).AssertFlash("error", "Seul un abonnement en cours peut être mis en pause")
	client.Delete(fmt.Sprintf("/abonnements/%d/pause", sub.ID))

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Pending, "paused_from": nil})
}

func TestAMembershipWithARefusedDebitKeepsBeingBilledEachMonth(t *testing.T) {
	client, _ := newBox(t)
	start, _ := date.Parse("2027-01-15")
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.StartDate, s.Status = start, models.PastDue
	}))

	if n := billOn(t, client, "2027-02-15"); n != 1 {
		t.Fatalf("billed %d memberships, want 1", n)
	}
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "due_date": "2027-02-15", "status": "pending"})
}

func TestTheProvidersMonthlyChargeIsNotChangedBehindItsBack(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	sub := stripeSubscription(client, nil)
	path := fmt.Sprintf("/abonnements/%d", sub.ID)
	form := map[string]any{"price_cents": sub.PriceCents, "payment_method": models.PayOnline, "notes": "tarif étudiant"}

	client.PutJSON(path, map[string]any{"price_cents": 5000, "payment_method": models.PayOnline}).
		AssertFlash("error", "Cet abonnement est prélevé chaque mois par le prestataire de paiement : son prix, son paiement et sa fin ne changent pas ici. Résilie-le, puis ajoute la formule voulue.")
	client.PutJSON(path, map[string]any{"price_cents": sub.PriceCents, "payment_method": "sepa"}).AssertFlash("error", "Cet abonnement est prélevé chaque mois par le prestataire de paiement : son prix, son paiement et sa fin ne changent pas ici. Résilie-le, puis ajoute la formule voulue.")
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "price_cents": sub.PriceCents, "payment_method": models.PayOnline})

	client.PutJSON(path, form)
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "notes": "tarif étudiant"})
	stripe.AssertNothingSent()
}

func TestNoSecondPaymentLinkForAMembershipTheProviderAlreadyCharges(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	sub := stripeSubscription(client, nil)

	client.Post(fmt.Sprintf("/abonnements/%d/lien-paiement", sub.ID), url.Values{}).
		AssertFlash("error", "Stripe prélève déjà cet abonnement chaque mois : pas besoin d'un nouveau lien de paiement")

	stripe.AssertNotSent(func(req *httpclienttest.Request) bool { return true })
}

func TestTheTypeOfAFormulaMembersHoldCannotChange(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.PackOffer)
	client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.OfferID = offer.ID }))
	form := offerForm("Carte 10 séances", 18000, nil)

	client.PutJSON(fmt.Sprintf("/formules/%d", offer.ID), form).
		AssertFlash("error", "Des adhérents ont eu cette formule : son type ne peut plus changer. Crée une nouvelle formule.")

	client.AssertDatabaseHas("offers", db.Values{"id": offer.ID, "kind": models.Pack})
}

func TestTheFirstOfTheMonthIsTheBoxsDayNotTheServers(t *testing.T) {
	client, _ := newBox(t)
	billOnTheFirst(t, client)
	provider := withStripe(client)
	// Half past midnight in Lyon on the 1st, still the 30th of April on a server in UTC...
	client.TravelTo(time.Date(2027, 5, 1, 0, 30, 0, 0, paris()).UTC())
	member := client.Create(factories.User)

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(client.Create(factories.Offer).ID)}, "start_date": {"2027-05-01"},
		"payment_method": {"online"}, "send_link": {"true"},
	})

	provider.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" && req.Data()["mode"] == "subscription"
	})
	provider.AssertNotSent(func(req *httpclienttest.Request) bool {
		_, anchored := req.Data()["subscription_data[billing_cycle_anchor]"]
		return anchored
	})
}

func TestAMissedDebitIsCollectedAtTheDeskWithoutLeavingSEPA(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.Status = models.PastDue }))
	payment := models.Payment{UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: sub.PriceCents, Status: "failed", Method: "sepa", Label: "Décembre"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/abonnements/%d/lien-paiement", sub.ID), url.Values{}).
		AssertFlash("error", "Cette formule ne se règle pas en ligne : un impayé s'encaisse à l'accueil (CB, espèces, chèque ou virement), sans changer son mode de paiement")
	client.PatchJSON(fmt.Sprintf("/paiements/%d", payment.ID), map[string]any{"status": "paid", "method": "cash"}).
		AssertFlash("toast", "Paiement encaissé")

	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "paid", "method": "cash"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active, "payment_method": "sepa", "checkout_url": ""})
}
