package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A product may be sold without counting its stock (a coffee, a drop-in towel), and a product that
// was sold is archived rather than deleted so the sales keep it. Every sale names its customer:
// the member's name is kept on the sale, so it survives the member's account.
func manageShopCatalogue(ctx context.Context) error {
	err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Boolean("track_stock").Default(true)
		table.Timestamp("archived_at").Nullable()
	})
	if err != nil {
		return err
	}
	for _, statement := range []string{
		`update sales set customer_name = trim(u.first_name || ' ' || u.last_name) from users u where u.id = sales.user_id and sales.customer_name = ''`,
		`update sales set customer_name = 'Client de passage' where customer_name = ''`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
