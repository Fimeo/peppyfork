package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Deleting a sale, a booking or a class looks up the rows that point at it, and the dashboard sums
// the shop sales by status and date.
func indexForeignKeysAndPaymentDates(ctx context.Context) error {
	for _, stmt := range []string{
		`create index if not exists payments_sale_id_index on payments (sale_id)`,
		`create index if not exists payments_booking_id_index on payments (booking_id)`,
		`create index if not exists no_shows_class_id_index on no_shows (class_id)`,
		`create index if not exists sales_status_created_at_index on sales (status, created_at)`,
		`create index if not exists stock_movements_sale_id_index on stock_movements (sale_id)`,
		`create index if not exists feed_posts_class_id_index on feed_posts (class_id)`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
