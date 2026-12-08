package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A member who booked and did not come may pay for it: the session stays used (as it always did,
// unless the box gives it back), a fee to collect, and bookings suspended for some days after too
// many absences in a while. Each absence keeps what it cost, so the team can waive it later...
func addNoShowPenalties(ctx context.Context) error {
	err := schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.Boolean("no_show_uses_session").Default(true)
		table.Integer("no_show_fee_cents").Default(0)
		table.Integer("no_show_ban_after").Default(0)
		table.Integer("no_show_ban_window_days").Default(30)
		table.Integer("no_show_ban_days").Default(7)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "no_shows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").References("bookings").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("class_id").References("classes").CascadeOnDelete()
		table.Timestamp("occurred_at")
		table.String("source").Length(10)
		table.Boolean("session_used").Default(true)
		table.ForeignID("payment_id").Nullable().References("payments").NullOnDelete()
		table.Timestamp("banned_until").Nullable()
		table.Timestamp("waived_at").Nullable()
		table.ForeignID("waived_by_id").Nullable().References("users").NullOnDelete()
		table.String("waive_reason").Default("")
		table.Timestamps()

		table.Unique("booking_id")
		table.Index("user_id", "occurred_at")
		table.Check("no_shows_source_check", "source in ('staff','checkin')")
	})
}
