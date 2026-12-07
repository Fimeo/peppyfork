package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBookingsTable(ctx context.Context) error {
	err := schema.Create(ctx, "bookings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("class_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").CascadeOnDelete()
		table.ForeignID("subscription_id").Nullable().References("subscriptions").NullOnDelete()
		table.String("kind").Default("member")
		table.String("guest_name").Default("")
		table.String("guest_email").Default("")
		table.String("guest_phone").Default("")
		table.String("status").Default("booked")
		table.Integer("waitlist_position").Nullable()
		table.String("attendance").Nullable()
		table.Boolean("forced").Default(false)
		table.Integer("price_cents").Default(0)
		table.Boolean("paid").Default(false)
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("class_id", "status")
		table.Index("user_id", "created_at")
		table.Check("bookings_kind_check", "kind in ('member','dropin','trial')")
		table.Check("bookings_status_check", "status in ('booked','waitlist','cancelled','late_cancel')")
		table.Check("bookings_attendance_check", "attendance in ('present','absent')")
		table.Check("bookings_who_check", "user_id is not null or guest_name <> ''")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "create unique index bookings_once on bookings (class_id, user_id) where user_id is not null and status in ('booked','waitlist')")

	return err
}
