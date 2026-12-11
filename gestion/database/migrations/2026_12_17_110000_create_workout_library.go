package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The library keeps sessions to reuse: the classic benchmarks, and the box's own formats. A session
// taken from a benchmark keeps its catalogue exercise, so members' scores count in their records.
func createWorkoutLibrary(ctx context.Context) error {
	err := schema.Create(ctx, "workout_templates", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("category").Length(20).Default("box")
		table.String("focus").Length(120).Default("")
		table.JSONB("blocks").Default("[]")
		table.String("score_type").Length(20).Nullable()
		table.ForeignID("exercise_id").Nullable().References("exercises").NullOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.ForeignID("exercise_id").Nullable().References("exercises").NullOnDelete()
	})
	if err != nil {
		return err
	}
	// A score on a benchmark WOD is both: on its WOD's leaderboard and in the exercise's records.
	return schema.Alter(ctx, "performances", func(table *schema.Blueprint) {
		table.DropCheck("performances_subject_check")
		table.Check("performances_subject_check", "exercise_id is not null or workout_id is not null")
	})
}
