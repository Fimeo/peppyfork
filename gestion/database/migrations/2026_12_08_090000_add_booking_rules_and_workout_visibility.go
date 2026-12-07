package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Offers get booking rules (quota per week or month, bookings ahead, what members see) and
// workouts a visibility instead of a published flag...
func addBookingRulesAndWorkoutVisibility(ctx context.Context) error {
	err := schema.Alter(ctx, "offers", func(table *schema.Blueprint) {
		table.RenameColumn("sessions_per_week", "max_sessions")
		table.String("quota_period").Length(10).Default("week")
		table.Integer("max_future_bookings").Nullable()
		table.Boolean("show_workout").Default(true)
		table.Boolean("show_attendees").Default(true)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.String("visibility").Length(10).Default("coaches")
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "update workouts set visibility = 'members' where published"); err != nil {
		return err
	}
	err = schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.DropColumn("published")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("wod_reveal").Length(20).Default("day_before")
	})
}
