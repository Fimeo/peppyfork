package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The box keeps a catalogue of lifts, skills and benchmarks, and its members log their results on
// them, or score a day's WOD. A score is a whole number in the unit of its type (grams, seconds,
// reps, metres, calories, or rounds with the extra reps beside them), and the type is copied on
// each result so that an old score keeps its meaning.
func addPerformanceTracking(ctx context.Context) error {
	const scoreTypes = "('load','time','reps','distance','rounds_reps','calories')"
	err := schema.Create(ctx, "exercises", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80).Unique()
		table.String("category").Length(20)
		table.String("score_type").Length(20)
		table.Text("description").Default("")
		table.Boolean("archived").Default(false)
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Check("exercises_category_check", "category in ('weightlifting','strength','gymnastics','cardio','benchmark','other')")
		table.Check("exercises_score_type_check", "score_type in "+scoreTypes)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "workouts", func(table *schema.Blueprint) {
		table.String("score_type").Length(20).Nullable()
		table.Check("workouts_score_type_check", "score_type is null or score_type in "+scoreTypes)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "performances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("exercise_id").Nullable().References("exercises").RestrictOnDelete()
		table.ForeignID("workout_id").Nullable().References("workouts").CascadeOnDelete()
		table.Date("date")
		table.String("score_type").Length(20)
		table.BigInteger("value")
		table.Integer("reps").Default(0)
		table.Boolean("rx").Default(true)
		table.Text("note").Default("")
		table.ForeignID("entered_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("user_id", "exercise_id")
		table.Unique("user_id", "workout_id")
		table.Index("workout_id")
		table.Check("performances_subject_check", "(exercise_id is null) <> (workout_id is null)")
		table.Check("performances_score_check", "value >= 0 and reps >= 0")
		table.Check("performances_score_type_check", "score_type in "+scoreTypes)
	})
}
