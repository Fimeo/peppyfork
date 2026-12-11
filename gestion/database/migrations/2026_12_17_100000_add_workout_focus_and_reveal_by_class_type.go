package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A session can announce its theme ahead of its detail, and each class type can reveal its
// sessions at its own time (a hidden CrossFit WOD, an open Hyrox plan).
func addWorkoutFocusAndRevealByClassType(ctx context.Context) error {
	if err := schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.String("focus").Length(120).Default("")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "class_types", func(table *schema.Blueprint) {
		table.String("wod_reveal").Length(20).Default("")
	})
}
