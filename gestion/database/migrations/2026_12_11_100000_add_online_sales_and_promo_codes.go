package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Members buy in their space the formulas the box sells online, a drop-in or their trial session,
// through the online payment flow. A class bought online is booked once its payment comes in: the
// payment keeps the class and the kind of booking until then. Promo codes take a share or an amount
// off the first payment of a formula, and the subscription keeps the code it was opened with.
func addOnlineSalesAndPromoCodes(ctx context.Context) error {
	err := schema.Alter(ctx, "offers", func(table *schema.Blueprint) {
		table.Boolean("sold_online").Default(false)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "promo_codes", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(40).Unique()
		table.String("description").Default("")
		table.String("discount_kind").Length(10)
		table.Integer("discount_value")
		table.Date("starts_on").Nullable()
		table.Date("ends_on").Nullable()
		table.Integer("max_uses").Nullable()
		table.Boolean("once_per_member").Default(true)
		table.Boolean("first_subscription_only").Default(false)
		table.JSONB("offer_ids").Default("[]")
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Check("promo_codes_discount_kind_check", "discount_kind in ('percent','amount')")
		table.Check("promo_codes_discount_value_check", "discount_value > 0 and (discount_kind <> 'percent' or discount_value <= 100)")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ForeignID("promo_code_id").Nullable().References("promo_codes").NullOnDelete()
		table.Integer("discount_cents").Default(0)
		table.Index("promo_code_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.ForeignID("class_id").Nullable().References("classes").NullOnDelete()
		table.String("booking_kind").Length(10).Default("")
	})
}
