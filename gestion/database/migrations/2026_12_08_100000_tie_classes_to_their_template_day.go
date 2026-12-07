package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A class generated from the weekly template is tied to its slot by day, not by start time, so a
// class moved on its own is not generated again at its old time...
func tieClassesToTheirTemplateDay(ctx context.Context) error {
	err := schema.Alter(ctx, "classes", func(table *schema.Blueprint) {
		table.Date("template_day").Nullable()
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update classes set template_day = (starts_at at time zone
		coalesce((select timezone from box_settings order by id limit 1), 'Europe/Paris'))::date
		where template_id is not null`)
	if err != nil {
		return err
	}
	return schema.Alter(ctx, "classes", func(table *schema.Blueprint) {
		table.DropUnique("classes_template_id_starts_at_unique")
		table.Unique("template_id", "template_day")
	})
}
