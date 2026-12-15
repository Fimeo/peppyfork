package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// connectStripeAccounts lets each box take its members' payments on its own Stripe account,
// connected to the platform's (Stripe Connect): the app calls Stripe for the box's account, and
// the money lands there. The account takes payments once Stripe has verified it.
func connectStripeAccounts(ctx context.Context) error {
	return schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("stripe_account_id").Length(255).Nullable().Unique()
		table.Boolean("stripe_charges_enabled").Default(false)
	})
}
