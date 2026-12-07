package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The registration fee is the desk's call for each subscription (a renewal or a change of formula
// usually waives it), so the subscription keeps the fee it was opened with. Existing ones are
// taken as charged with their formula's fee.
func addSubscriptionRegistrationFee(ctx context.Context) error {
	err := schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.Integer("registration_fee_cents").Default(0)
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update subscriptions s set registration_fee_cents = o.registration_fee_cents from offers o where o.id = s.offer_id`)
	return err
}
