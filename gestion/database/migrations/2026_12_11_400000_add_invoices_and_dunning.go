package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Every paid payment gets an invoice, and every refund a credit note, numbered without gaps per
// box, kind and year. Both are frozen once issued: the database refuses to change or delete them.
// Refused payments are followed up in steps the box sets, and may suspend the member's bookings.
func addInvoicesAndDunning(ctx context.Context) error {
	err := schema.Alter(ctx, "box_settings", func(table *schema.Blueprint) {
		table.String("legal_name").Default("")
		table.String("legal_form").Default("")
		table.String("siret").Length(20).Default("")
		table.String("vat_number").Length(20).Default("")
		table.Boolean("vat_exempt").Default(false)
		table.Integer("vat_rate_services").Default(2000)
		table.Integer("vat_rate_goods").Default(2000)
		table.Text("invoice_footer").Default("")
		table.Boolean("invoice_email").Default(false)
		table.JSON("dunning_steps").Default(`[{"days":3,"template":"payment_reminder_1"},{"days":7,"template":"payment_reminder_2"},{"days":14,"template":"payment_reminder_3"}]`)
		table.Integer("dunning_suspend_days").Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Timestamp("failed_at").Nullable()
		table.Integer("dunning_stage").Default(0)
	})
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `update payments set failed_at = updated_at where status = 'failed'`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `create index payments_status_failed_at_index on payments (status, failed_at)`); err != nil {
		return err
	}

	err = schema.Create(ctx, "invoice_sequences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("box_id").References("box_settings").CascadeOnDelete()
		table.String("kind").Length(20)
		table.Integer("year")
		table.Integer("last_number").Default(0)
		table.Timestamps()

		table.Unique("box_id", "kind", "year")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("box_id").References("box_settings")
		table.String("kind").Length(20)
		table.String("number").Length(30)
		table.Integer("year")
		table.Integer("sequence")
		table.ForeignID("payment_id").Nullable().References("payments")
		table.ForeignID("credited_invoice_id").Nullable().References("invoices")
		table.BigInteger("user_id").Nullable()
		table.Timestamp("issued_at")
		table.String("customer_name").Default("")
		table.String("customer_email").Default("")
		table.String("customer_address").Default("")
		table.JSON("seller")
		table.JSON("lines")
		table.Integer("total_excl_cents")
		table.Integer("total_vat_cents")
		table.Integer("total_incl_cents")
		table.String("payment_method").Default("")
		table.String("reason").Default("")
		table.Timestamps()

		table.Unique("box_id", "kind", "year", "sequence")
		table.Unique("box_id", "number")
		table.Index("payment_id")
		table.Index("credited_invoice_id")
		table.Index("user_id", "issued_at")
		table.Index("issued_at")
		table.Check("invoices_kind_check", "kind in ('invoice','credit_note')")
		table.Check("invoices_credit_check", "(kind = 'credit_note') = (credited_invoice_id is not null)")
		table.Check("invoices_total_check", "total_incl_cents = total_excl_cents + total_vat_cents and total_incl_cents >= 0")
	})
	if err != nil {
		return err
	}

	statements := []string{
		`create function invoices_are_frozen() returns trigger language plpgsql as $$
		begin
			raise exception 'an issued invoice or credit note cannot be changed or deleted';
		end $$`,
		`create trigger invoices_frozen before update or delete on invoices for each row execute function invoices_are_frozen()`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
