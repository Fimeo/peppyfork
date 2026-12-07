package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The box's own colours replace the default accent, in the back office and the member space.
func addBoxColors(ctx context.Context) error {
	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("primary_color").Length(7).Default("#d8ff3e")
		table.String("secondary_color").Length(7).Default("#9db4ff")
	})
}
