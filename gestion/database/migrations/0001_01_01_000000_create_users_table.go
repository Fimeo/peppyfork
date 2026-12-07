package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("first_name")
		table.String("last_name").Default("")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password").Default("")
		table.RememberToken()
		table.String("role").Default("member")
		table.String("status").Default("active")
		table.String("phone").Default("")
		table.Date("birthdate").Nullable()
		table.String("address").Default("")
		table.String("zip").Default("")
		table.String("city").Default("")
		table.String("emergency_contact").Default("")
		table.Text("iban").Nullable()
		table.String("iban_last4").Default("")
		table.String("bic").Default("")
		table.String("iban_holder").Default("")
		table.Timestamp("sepa_mandate_at").Nullable()
		table.String("stripe_customer_id").Default("")
		table.Date("medical_certificate_until").Nullable()
		table.Text("notes").Default("")
		table.String("source").Default("")
		table.Integer("hourly_rate_cents").Default(0)
		table.String("color").Default("")
		table.Timestamp("last_login_at").Nullable()
		table.Timestamps()

		table.Index("role", "status")
		table.Check("users_role_check", "role in ('owner','admin','coach','member')")
		table.Check("users_status_check", "status in ('active','archived')")
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
