package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func offerForm(name string, priceCents int64, maxSessions any) map[string]any {
	return map[string]any{"name": name, "kind": "membership", "price_cents": priceCents, "quota_period": "week",
		"max_sessions": maxSessions, "show_workout": true, "show_attendees": true, "active": true, "position": 1}
}

func TestANewVersionIsForNewMembersWhileCurrentOnesKeepTheirs(t *testing.T) {
	client, _ := newBox(t)
	old := client.Create(factories.Offer)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.OfferID, s.PriceCents = old.ID, old.PriceCents
	}))

	client.PostJSON(fmt.Sprintf("/formules/%d/versions", old.ID), offerForm("Illimité 2027", 9900, 5)).
		AssertFlash("toast", "Nouvelle version de Illimité proposée aux nouveaux adhérents : les abonnés actuels gardent l'ancienne")

	version, err := model.Query[models.Offer]().WhereEq("name", "Illimité 2027").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("offers", db.Values{"id": old.ID, "active": false, "replaced_by_id": version.ID, "price_cents": 8900, "max_sessions": nil})
	client.AssertDatabaseHas("offers", db.Values{"id": version.ID, "active": true, "price_cents": 9900, "max_sessions": 5})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "offer_id": old.ID, "price_cents": 8900})

	client.PostJSON(fmt.Sprintf("/formules/%d/versions", old.ID), offerForm("Encore", 1, nil)).
		AssertFlash("error", "Cette formule a déjà été remplacée : modifie sa dernière version")
}

func TestAFormerFormulaCanStillBeGivenAsASpecialPrice(t *testing.T) {
	client, _ := newBox(t)
	old := client.Create(factories.Offer.State(func(_ *factory.Faker, o *models.Offer) { o.Active = false }))
	member := client.Create(factories.User)

	client.PostJSON(fmt.Sprintf("/adherents/%d/abonnements", member.ID), map[string]any{
		"offer_id": old.ID, "start_date": "2026-12-01", "payment_method": "cash", "price_cents": 7000,
	})

	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": member.ID, "offer_id": old.ID, "price_cents": 7000})
}

func TestCorrectingAFormulaForAllKeepsEachMembersPrice(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.OfferID, s.PriceCents = offer.ID, offer.PriceCents
	}))

	client.PutJSON(fmt.Sprintf("/formules/%d", offer.ID), offerForm("Illimité (corrigé)", 12000, nil))

	client.AssertDatabaseHas("offers", db.Values{"id": offer.ID, "name": "Illimité (corrigé)", "price_cents": 12000})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "price_cents": 8900})
}

func TestTheDeskDecidesWhetherToChargeTheRegistrationFee(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(func(_ *factory.Faker, o *models.Offer) { o.RegistrationFeeCents = 3000 }))
	charged, waived := client.Create(factories.User), client.Create(factories.User)
	form := func(extra map[string]any) map[string]any {
		f := map[string]any{"offer_id": offer.ID, "start_date": "2026-12-01", "payment_method": "cash", "price_cents": 8900}
		for k, v := range extra {
			f[k] = v
		}
		return f
	}

	client.PostJSON(fmt.Sprintf("/adherents/%d/abonnements", charged.ID), form(nil))
	client.PostJSON(fmt.Sprintf("/adherents/%d/abonnements", waived.ID), form(map[string]any{"registration_fee_cents": 0}))

	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": charged.ID, "registration_fee_cents": 3000})
	client.AssertDatabaseHas("payments", db.Values{"user_id": charged.ID, "amount_cents": 11900})
	client.AssertDatabaseHas("subscriptions", db.Values{"user_id": waived.ID, "registration_fee_cents": 0})
	client.AssertDatabaseHas("payments", db.Values{"user_id": waived.ID, "amount_cents": 8900})
}
