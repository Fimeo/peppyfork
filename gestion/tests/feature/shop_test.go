package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
)

func TestASaleTakesTheItemsOutOfStock(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.PostJSON("/ventes", map[string]any{
		"lines": []map[string]any{{"product_id": product.ID, "quantity": 3}}, "payment_method": "cash",
	})

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 7})
	client.AssertDatabaseHas("sales", db.Values{"total_cents": 3600, "status": "paid"})
	client.AssertDatabaseHas("payments", db.Values{"amount_cents": 3600, "status": "paid", "method": "cash"})
}

func TestASaleCannotExceedTheStock(t *testing.T) {
	client, _ := newBox(t)
	product := client.Create(factories.Product)

	client.PostJSON("/ventes", map[string]any{
		"lines": []map[string]any{{"product_id": product.ID, "quantity": 11}}, "payment_method": "card",
	})

	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 10})
	client.AssertDatabaseCount("sales", 0)
}
