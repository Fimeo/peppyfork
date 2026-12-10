package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A box may let someone try more than once before choosing a formula, or not at all.
func addTrialsPerPerson(ctx context.Context) error {
	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.Integer("trials_per_person").Default(1)
	})
}
