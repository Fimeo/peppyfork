package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The box chooses when monthly memberships are due: on the day each one started, or on the 1st of
// the month with a first month paid pro rata. Each subscription keeps the choice it was opened
// with, so changing the setting never moves the due day of a running membership.
func addBillingAnchor(ctx context.Context) error {
	err := schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("billing_anchor").Length(20).Default("anniversary")
	})
	if err != nil {
		return err
	}
	return schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.String("billing_anchor").Length(20).Default("anniversary")
	})
}
