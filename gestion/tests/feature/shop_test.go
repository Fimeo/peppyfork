package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func cart(product models.Product, quantity int, extra map[string]any) map[string]any {
	body := map[string]any{"lines": []map[string]any{{"product_id": product.ID, "quantity": quantity}}, "payment_method": "cash"}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func TestASaleTakesTheItemsOutOfStock(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.PostJSON("/ventes", cart(product, 3, map[string]any{"customer_name": "Client de passage"}))

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 7})
	client.AssertDatabaseHas("sales", db.Values{"total_cents": 3600, "status": "paid", "customer_name": "Client de passage"})
	client.AssertDatabaseHas("payments", db.Values{"amount_cents": 3600, "status": "paid", "method": "cash"})
}

func TestASaleCannotExceedTheStock(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.PostJSON("/ventes", cart(product, 11, map[string]any{"customer_name": "Léa"}))

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 10})
	client.AssertDatabaseCount("sales", 0)
}

func TestEverySaleNamesItsCustomerAndItsPayment(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	member := client.Create(factories.User)

	client.PostJSON("/ventes", cart(product, 1, nil)).AssertFlash("error", "Indique l'adhérent ou le nom du client")
	client.AssertDatabaseCount("sales", 0)

	client.PostJSON("/ventes", cart(product, 2, map[string]any{"user_id": member.ID}))

	sale, err := model.Query[models.Sale]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("sales", db.Values{"id": sale.ID, "user_id": member.ID, "customer_name": member.Name()})
	client.AssertDatabaseHas("payments", db.Values{"sale_id": sale.ID, "user_id": member.ID,
		"label": fmt.Sprintf("Boutique n°%d · 2× Shaker", sale.ID)})
	client.Get(fmt.Sprintf("/adherents/%d", member.ID)).AssertOK().AssertSee("2× Shaker")
}

func TestTheDeskCanTellAfterwardsWhoASaleWasFor(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	member := client.Create(factories.User)
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"customer_name": "Inconnu"}))
	sale, _ := model.Query[models.Sale]().First(client.Context())

	client.PutJSON(fmt.Sprintf("/ventes/%d/client", sale.ID), map[string]any{"user_id": member.ID})

	client.AssertDatabaseHas("sales", db.Values{"id": sale.ID, "user_id": member.ID, "customer_name": member.Name()})
	client.AssertDatabaseHas("payments", db.Values{"sale_id": sale.ID, "user_id": member.ID})
}

func TestASaleOnAMembersTabStaysWithAMember(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	member := client.Create(factories.User)
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"user_id": member.ID, "payment_method": "account"}))
	sale, _ := model.Query[models.Sale]().First(client.Context())

	client.PutJSON(fmt.Sprintf("/ventes/%d/client", sale.ID), map[string]any{"customer_name": "Quelqu'un"}).
		AssertFlash("error", "Cette vente est à régler sur le compte d'un adhérent : choisis un adhérent")

	client.AssertDatabaseHas("payments", db.Values{"sale_id": sale.ID, "user_id": member.ID, "status": "pending"})
}

func TestAProductWithoutStockTrackingSellsWithoutCounting(t *testing.T) {
	client, _ := newBox(t)
	coffee := client.Create(factories.Product.State(func(_ *factory.Faker, p *models.Product) {
		p.Name, p.PriceCents, p.Stock, p.TrackStock = "Café", 150, 0, false
	}))

	client.PostJSON("/ventes", cart(coffee, 4, map[string]any{"customer_name": "Léa"}))
	client.Post(fmt.Sprintf("/produits/%d/stock", coffee.ID), url.Values{"delta": {"5"}, "reason": {"purchase"}}).
		AssertFlash("error", "Le stock de Café n'est pas suivi : active le suivi du stock sur sa fiche")

	client.AssertDatabaseHas("sales", db.Values{"total_cents": 600})
	client.AssertDatabaseHas("products", db.Values{"id": coffee.ID, "stock": 0})
	client.AssertDatabaseEmpty("stock_movements")
}

func TestASoldProductIsArchivedAndANeverSoldOneDeleted(t *testing.T) {
	client, _ := newBox(t)
	sold, unsold := client.Create(factories.Product), client.Create(factories.Product)
	client.PostJSON("/ventes", cart(sold, 1, map[string]any{"customer_name": "Léa"}))

	client.Delete(fmt.Sprintf("/produits/%d", sold.ID)).AssertFlash("toast", "Shaker archivé : il reste dans l'historique des ventes")
	client.Delete(fmt.Sprintf("/produits/%d", unsold.ID)).AssertFlash("toast", "Shaker supprimé")

	client.AssertDatabaseMissing("products", db.Values{"id": unsold.ID})
	client.AssertDatabaseHas("products", db.Values{"id": sold.ID, "active": false})
	client.PostJSON("/ventes", cart(sold, 1, map[string]any{"customer_name": "Léa"})).AssertFlash("error", "Shaker n'est plus en vente")

	client.Post(fmt.Sprintf("/produits/%d/restauration", sold.ID), nil)
	client.AssertDatabaseHas("products", db.Values{"id": sold.ID, "active": true, "archived_at": nil})
}
