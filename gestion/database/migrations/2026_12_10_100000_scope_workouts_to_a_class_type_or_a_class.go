package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A session is written once per day and class type, and covers every class of that type that day;
// one class may have its own instead. The class's type is kept on its own session, so that the
// week reads by type. An own session goes with its class: a class is only ever removed when nobody
// booked it, so no member's score is lost with it.
func scopeWorkoutsToAClassTypeOrAClass(ctx context.Context) error {
	err := schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.ForeignID("class_id").Nullable().References("classes").CascadeOnDelete()
		table.Unique("class_id")
		table.Check("workouts_class_has_its_type_check", "class_id is null or class_type_id is not null")
	})
	if err != nil {
		return err
	}
	for _, query := range []string{
		"create unique index workouts_day_type_unique on workouts (date, class_type_id) where class_id is null",
		"create unique index workouts_day_all_types_unique on workouts (date) where class_id is null and class_type_id is null",
	} {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}
