package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The references a payment provider hands out are stored with the provider's name, so the box
// can move to another provider (or a solution of its own) without the app knowing Stripe...
func makePaymentsProviderAgnostic(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.RenameColumn("stripe_customer_id", "payment_customer_ref")
		table.String("payment_provider").Default("")
		table.String("payment_mandate_ref").Default("")
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.RenameColumn("stripe_subscription_id", "provider_subscription_ref")
		table.RenameColumn("stripe_checkout_url", "checkout_url")
		table.String("payment_provider").Default("")
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.RenameColumn("stripe_ref", "provider_ref")
		table.String("provider").Default("")
	})
	if err != nil {
		return err
	}
	for _, statement := range []string{
		`update users set payment_provider = 'stripe' where payment_customer_ref <> ''`,
		`update subscriptions set payment_provider = 'stripe' where provider_subscription_ref <> '' or payment_method = 'stripe'`,
		`update payments set provider = 'stripe' where provider_ref <> '' or method = 'stripe'`,
		`update subscriptions set payment_method = 'online' where payment_method = 'stripe'`,
		`update payments set method = 'online' where method = 'stripe'`,
		`drop index payments_stripe_ref_unique`,
		`create unique index payments_provider_ref_unique on payments (provider, provider_ref) where provider_ref <> ''`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
