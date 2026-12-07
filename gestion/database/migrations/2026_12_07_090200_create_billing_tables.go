package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBillingTables(ctx context.Context) error {
	err := schema.Create(ctx, "offers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("kind")
		table.Text("description").Default("")
		table.Integer("price_cents").Default(0)
		table.Integer("registration_fee_cents").Default(0)
		table.Integer("sessions_per_week").Nullable()
		table.Integer("sessions_count").Nullable()
		table.Integer("validity_days").Nullable()
		table.Integer("commitment_months").Default(0)
		table.Boolean("active").Default(true)
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Check("offers_kind_check", "kind in ('membership','pack','trial','dropin')")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("offer_id").Constrained()
		table.String("status").Default("active")
		table.Date("start_date")
		table.Date("end_date").Nullable()
		table.Date("commitment_until").Nullable()
		table.Integer("sessions_left").Nullable()
		table.Integer("price_cents")
		table.String("payment_method").Default("sepa")
		table.String("stripe_subscription_id").Default("")
		table.Text("stripe_checkout_url").Default("")
		table.Date("paused_from").Nullable()
		table.Date("paused_until").Nullable()
		table.Text("notes").Default("")
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
		table.Index("status", "end_date")
		table.Check("subscriptions_status_check", "status in ('pending','active','paused','past_due','cancelled','expired')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("subscription_id").Nullable().References("subscriptions").NullOnDelete()
		table.BigInteger("sale_id").Nullable()
		table.BigInteger("booking_id").Nullable()
		table.String("label").Default("")
		table.Integer("amount_cents")
		table.String("status").Default("pending")
		table.String("method").Default("other")
		table.String("stripe_ref").Default("")
		table.Date("due_date").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.String("failure_reason").Default("")
		table.Timestamps()

		table.Index("created_at")
		table.Check("payments_status_check", "status in ('pending','paid','failed','refunded','cancelled')")
	})
}
