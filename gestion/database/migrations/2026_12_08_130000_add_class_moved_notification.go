package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Members are told when the box moves a class they booked, unless the box turns it off...
func addClassMovedNotification(ctx context.Context) error {
	if _, err := db.Exec(ctx, `update box_settings set notifications = notifications || '{"class_moved":true}'::jsonb`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `alter table box_settings alter column notifications set default
		'{"booking_confirmation":true,"booking_cancelled":true,"waitlist_promoted":true,"class_cancelled":true,"class_moved":true,"subscription_expiry":true,"payment_failed":true,"new_feed_post":true,"welcome":true,"low_stock_alert":true}'::jsonb`)
	return err
}
