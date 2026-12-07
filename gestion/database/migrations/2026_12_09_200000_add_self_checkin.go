package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Members check in on their own, by scanning the QR code shown at the entrance or from their
// position at the box. The box chooses the methods, where it is and when check-in opens; a
// booking keeps when and how its member checked in...
func addSelfCheckin(ctx context.Context) error {
	err := schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.Boolean("checkin_enabled").Default(false)
		table.Boolean("checkin_qr").Default(true)
		table.Boolean("checkin_geo").Default(false)
		table.Double("latitude").Nullable()
		table.Double("longitude").Nullable()
		table.Integer("checkin_radius_m").Default(150)
		table.Integer("checkin_opens_minutes").Default(30)
		table.Integer("checkin_closes_minutes").Default(15)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "bookings", func(table *schema.Blueprint) {
		table.Timestamp("checked_in_at").Nullable()
		table.String("checkin_method").Length(10).Nullable()
		table.Check("bookings_checkin_method_check", "checkin_method in ('qr','geo','desk')")
	})
}
