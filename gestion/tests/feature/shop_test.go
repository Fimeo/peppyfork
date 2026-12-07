package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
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

func TestCancellingASaleRefundsWhatWasPaidAndCancelsWhatWasOwed(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	member := client.Create(factories.User)
	client.PostJSON("/ventes", cart(product, 2, map[string]any{"customer_name": "Léa"}))
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"user_id": member.ID, "payment_method": "account"}))
	sales, _ := model.Query[models.Sale]().OrderBy("id").Get(client.Context())

	for _, sale := range sales {
		client.Post(fmt.Sprintf("/ventes/%d/annulation", sale.ID), nil).AssertFlash("toast", "Vente annulée, articles remis en stock")
	}

	client.AssertDatabaseHas("payments", db.Values{"sale_id": sales[0].ID, "status": "refunded"})
	client.AssertDatabaseHas("payments", db.Values{"sale_id": sales[1].ID, "status": "cancelled"})
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 10})
}

func TestASaleIsCancelledOnlyOnceEvenFromAStaleCopy(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	client.PostJSON("/ventes", cart(product, 3, map[string]any{"customer_name": "Léa"}))
	sale, _ := model.Query[models.Sale]().First(client.Context())

	for range 2 {
		if err := actions.CancelSale(client.Context(), sale); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 10})
	client.AssertDatabaseCount("stock_movements", 2)
}

func TestAStockMovementReadsTheCurrentStock(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	client.PostJSON("/ventes", cart(product, 8, map[string]any{"customer_name": "Léa"}))

	err := actions.MoveStock(client.Context(), product, -5, "loss", "")

	if err == nil || err.Error() != "Le stock de Shaker ne peut pas devenir négatif" {
		t.Fatalf("got %v, want the negative stock refusal", err)
	}
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 2})
}

func TestStoppingStockTrackingClearsTheStockWithoutAnAlert(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.Put(fmt.Sprintf("/produits/%d", product.ID), url.Values{"name": {"Shaker"}, "price_cents": {"1200"},
		"low_stock_threshold": {"3"}, "active": {"true"}, "track_stock": {"false"}}).AssertFlash("toast", "Produit modifié")

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 0, "track_stock": false})
	client.AssertDatabaseHas("stock_movements", db.Values{"product_id": product.ID, "delta": -10, "reason": "adjust"})
	client.AssertDatabaseEmpty("sent_emails")
	client.Get("/").AssertOK().AssertProp("lowStock", []any{})
}

func TestTheLowStockAlertGoesOutOnlyWhenTheThresholdIsCrossed(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.PostJSON("/ventes", cart(product, 6, map[string]any{"customer_name": "Léa"}))
	client.AssertDatabaseEmpty("sent_emails")
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"customer_name": "Léa"}))
	client.AssertDatabaseCount("sent_emails", 1)
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"customer_name": "Léa"}))
	client.AssertDatabaseCount("sent_emails", 1)
}

func TestTheMonthMarginKeepsTheCostOfTheDayOfTheSale(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product.State(func(_ *factory.Faker, p *models.Product) { p.CostCents = 500 }))
	client.PostJSON("/ventes", cart(product, 2, map[string]any{"customer_name": "Léa"}))

	client.Put(fmt.Sprintf("/produits/%d", product.ID), url.Values{"name": {"Shaker"}, "price_cents": {"1200"}, "cost_cents": {"900"},
		"low_stock_threshold": {"3"}, "active": {"true"}, "track_stock": {"true"}})

	client.Get("/boutique").AssertOK().AssertProp("summary.month_cents", 2400).AssertProp("summary.month_margin", 1400)
}

func TestTheMonthSummaryStartsOnTheFirstInTheBoxTimezone(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	client.TravelTo(time.Date(2027, 4, 15, 12, 0, 0, 0, time.UTC))
	client.PostJSON("/ventes", cart(product, 1, map[string]any{"customer_name": "Léa"}))

	client.TravelTo(time.Date(2027, 4, 30, 22, 30, 0, 0, time.UTC))

	client.Get("/boutique").AssertOK().AssertProp("summary.month_sales", 0)
}

func TestACartLineNeedsAReasonableQuantity(t *testing.T) {
	client, _ := newBox(t)
	coffee := client.Create(factories.Product.State(func(_ *factory.Faker, p *models.Product) { p.TrackStock = false }))

	client.PostJSON("/ventes", cart(coffee, 5000000000, map[string]any{"customer_name": "Léa"})).AssertInvalid("lines.0.quantity")
	client.PostJSON("/ventes", cart(coffee, 0, map[string]any{"customer_name": "Léa"})).AssertInvalid("lines.0.quantity")

	client.AssertDatabaseCount("sales", 0)
}

func TestACoachSellsButLeavesCancellationsAndTheCatalogueToManagers(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)
	coach := client.Create(factories.Coach)
	client = client.ActingAs(&coach)

	client.PostJSON("/ventes", cart(product, 1, map[string]any{"customer_name": "Léa"}))
	sale, _ := model.Query[models.Sale]().First(client.Context())

	client.Post(fmt.Sprintf("/ventes/%d/annulation", sale.ID), nil).AssertForbidden()
	client.Delete(fmt.Sprintf("/produits/%d", product.ID)).AssertForbidden()
	client.Post(fmt.Sprintf("/produits/%d/stock", product.ID), url.Values{"delta": {"5"}, "reason": {"purchase"}}).AssertForbidden()
	client.AssertDatabaseHas("sales", db.Values{"id": sale.ID, "status": "paid"})
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 9})
}

func TestAProductPriceIsCappedAtTenThousandEuros(t *testing.T) {
	client, _ := newBox(t)
	product := func(price, cost int64) map[string]any {
		return map[string]any{"name": "Kettlebell", "price_cents": price, "cost_cents": cost, "track_stock": false}
	}

	client.PostJSON("/produits", product(1_000_001, 0)).AssertInvalid("price_cents")
	client.PostJSON("/produits", product(4500, 1_000_001)).AssertInvalid("cost_cents")
	client.AssertDatabaseCount("products", 0)

	client.PostJSON("/produits", product(1_000_000, 4000))
	client.AssertDatabaseHas("products", db.Values{"name": "Kettlebell", "price_cents": 1_000_000})
}
