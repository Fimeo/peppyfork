package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBoxSettingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "box_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("description").Default("")
		table.String("address").Default("")
		table.String("zip").Default("")
		table.String("city").Default("")
		table.String("phone").Default("")
		table.String("email").Default("")
		table.String("website").Default("")
		table.String("instagram").Default("")
		table.String("logo_path").Default("")
		table.String("timezone").Default("Europe/Paris")
		table.Integer("booking_window_days").Default(14)
		table.Integer("cancellation_hours").Default(4)
		table.Integer("booking_closes_minutes").Default(0)
		table.Boolean("waitlist_enabled").Default(true)
		table.Boolean("late_cancel_uses_session").Default(true)
		table.Integer("dropin_price_cents").Default(2000)
		table.Integer("trial_price_cents").Default(0)
		table.JSONB("notifications").Default(`{"booking_confirmation":true,"booking_cancelled":true,"waitlist_promoted":true,"class_cancelled":true,"subscription_expiry":true,"payment_failed":true,"new_feed_post":true,"welcome":true,"low_stock_alert":true}`)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "insert into box_settings (name, created_at, updated_at) values ('Ma box', now(), now())")

	return err
}
