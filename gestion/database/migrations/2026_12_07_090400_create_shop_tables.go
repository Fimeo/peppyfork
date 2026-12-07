package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createShopTables(ctx context.Context) error {
	err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("category").Default("")
		table.String("sku").Default("")
		table.Integer("price_cents").Default(0)
		table.Integer("cost_cents").Default(0)
		table.Integer("stock").Default(0)
		table.Integer("low_stock_threshold").Default(3)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "sales", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("customer_name").Default("")
		table.Integer("total_cents")
		table.String("payment_method").Default("card")
		table.String("status").Default("paid")
		table.Text("note").Default("")
		table.ForeignID("seller_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Check("sales_status_check", "status in ('paid','cancelled')")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "sale_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained()
		table.String("name")
		table.Integer("quantity")
		table.Integer("unit_price_cents")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Integer("delta")
		table.String("reason")
		table.ForeignID("sale_id").Nullable().References("sales").NullOnDelete()
		table.Text("note").Default("")
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("product_id", "created_at")
		table.Check("stock_movements_reason_check", "reason in ('purchase','sale','adjust','loss','return','sale_cancel')")
	})
}
