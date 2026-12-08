package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A member who doesn't check in is only marked absent when the box asks members to check in every
// time; otherwise the coach takes attendance by hand.
func addCheckinRequired(ctx context.Context) error {
	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.Boolean("checkin_required").Default(false)
	})
}
