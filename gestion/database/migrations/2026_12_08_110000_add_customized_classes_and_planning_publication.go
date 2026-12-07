package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A class changed by hand no longer follows its weekly slot, and the box chooses how far ahead its
// members see the planning...
func addCustomizedClassesAndPlanningPublication(ctx context.Context) error {
	err := schema.Alter(ctx, "classes", func(table *schema.Blueprint) {
		table.Boolean("customized").Default(false)
	})
	if err != nil {
		return err
	}
	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("planning_publication").Length(20).Default("rolling")
		table.Integer("planning_visible_days").Default(28)
		table.Integer("planning_publish_weekday").Default(7)
		table.String("planning_publish_time").Length(5).Default("18:00")
	})
}
