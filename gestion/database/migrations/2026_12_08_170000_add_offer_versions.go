package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A formula whose price or rules change gets a new version for new members, while the members
// already on it keep the old one: the old version points to the one that replaced it.
func addOfferVersions(ctx context.Context) error {
	return schema.Alter(ctx, "offers", func(table *schema.Blueprint) {
		table.ForeignID("replaced_by_id").Nullable().References("offers").NullOnDelete()
	})
}
