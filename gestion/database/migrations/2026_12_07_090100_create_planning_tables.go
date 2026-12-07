package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanningTables(ctx context.Context) error {
	err := schema.Create(ctx, "class_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("color").Default("#d8ff3e")
		table.Text("description").Default("")
		table.Integer("default_capacity").Default(14)
		table.Integer("default_duration_min").Default(60)
		table.Boolean("archived").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "schedule_templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("class_type_id").Constrained()
		table.Integer("weekday")
		table.String("start_time").Length(5)
		table.Integer("duration_min").Default(60)
		table.Integer("capacity").Default(14)
		table.ForeignID("coach_id").Nullable().References("users").NullOnDelete()
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Check("schedule_templates_weekday_check", "weekday between 1 and 7")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "classes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("class_type_id").Constrained()
		table.ForeignID("template_id").Nullable().References("schedule_templates").NullOnDelete()
		table.ForeignID("coach_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("assistant_id").Nullable().References("users").NullOnDelete()
		table.String("title").Default("")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at")
		table.Integer("capacity")
		table.Text("notes").Default("")
		table.Timestamp("cancelled_at").Nullable()
		table.String("cancel_reason").Default("")
		table.Timestamps()

		table.Index("starts_at")
		table.Unique("template_id", "starts_at")
		table.Check("classes_time_check", "ends_at > starts_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "workouts", func(table *schema.Blueprint) {
		table.ID()
		table.Date("date")
		table.ForeignID("class_type_id").Nullable().References("class_types").NullOnDelete()
		table.String("title").Default("")
		table.JSONB("blocks").Default("[]")
		table.Text("coach_notes").Default("")
		table.Boolean("published").Default(false)
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("date")
	})
}
