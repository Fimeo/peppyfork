package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A sale keeps the purchase price of the day, like its selling price, so changing a product's
// cost later does not rewrite the margin of past months. Past sales take the current cost, the
// best figure there is for them.
func snapshotSaleItemCosts(ctx context.Context) error {
	err := schema.Alter(ctx, "sale_items", func(table *schema.Blueprint) {
		table.Integer("unit_cost_cents").Default(0)
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update sale_items set unit_cost_cents = p.cost_cents from products p where p.id = sale_items.product_id`)
	return err
}
