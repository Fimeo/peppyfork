package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

func TestTheAccountingExportDetailsWhatEachPaymentPaidFor(t *testing.T) {
	client, _ := newBox(t)
	shaker := client.Create(factories.Product)
	towel := client.Create(factories.Product.State(func(_ *factory.Faker, p *models.Product) {
		p.Name, p.PriceCents, p.TrackStock = "Serviette", 500, false
	}))
	member := client.Create(factories.User)
	client.PostJSON("/ventes", map[string]any{"lines": []map[string]any{
		{"product_id": shaker.ID, "quantity": 2}, {"product_id": towel.ID, "quantity": 1},
	}, "payment_method": "card", "customer_name": "Julien (drop-in)"})
	client.PostJSON(fmt.Sprintf("/adherents/%d/abonnements", member.ID), map[string]any{
		"offer_id": client.Create(factories.Offer).ID, "start_date": "2026-12-01", "payment_method": "transfer",
	})

	client.Get("/paiements/export").AssertOK().AssertDownload("paiements.csv").AssertSeeInOrder(
		"Julien (drop-in)", "Boutique;Shaker;2;12,00;24,00;CB sur place",
		"Julien (drop-in)", "Boutique;Serviette;1;5,00;5,00;CB sur place",
		member.Name(), "Abonnement;Illimité;1;89,00;89,00;Virement;;;À encaisser",
	)
}
