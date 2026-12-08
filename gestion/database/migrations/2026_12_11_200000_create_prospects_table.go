package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Prospects are the people who may join the box: a trial form sent from the website, someone
// asking at the desk or on social networks. The team follows each one along a pipeline until they
// subscribe or are lost. A prospect gets an account (user_id) once a trial is booked, as every
// trial is tied to an account with a phone. Class types say whether a trial may be booked on them.
func createProspectsTable(ctx context.Context) error {
	err := schema.Create(ctx, "prospects", func(table *schema.Blueprint) {
		table.ID()
		table.String("first_name").Length(80)
		table.String("last_name").Length(80).Default("")
		table.String("email").Default("")
		table.String("phone").Length(30).Default("")
		table.String("level").Length(20).Default("")
		table.Text("goal").Default("")
		table.String("source").Length(20).Default("form")
		table.String("status").Length(20).Default("new")
		table.String("lost_reason").Default("")
		table.Text("notes").Default("")
		table.Date("next_follow_up").Nullable()
		table.ForeignID("assigned_to_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("booking_id").Nullable().References("bookings").NullOnDelete()
		table.Timestamp("consent_at").Nullable()
		table.Timestamp("converted_at").Nullable()
		table.Timestamps()

		table.Index("status", "next_follow_up")
		table.Index("email")
		table.Index("user_id")
		table.Check("prospects_source_check", "source in ('form','desk','social','referral','other')")
		table.Check("prospects_status_check", "status in ('new','contacted','trial_booked','trial_done','converted','lost')")
		table.Check("prospects_level_check", "level in ('','beginner','active','crossfit')")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "class_types", func(table *schema.Blueprint) {
		table.Boolean("open_to_trials").Default(true)
	})
}
