package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunicationTables(ctx context.Context) error {
	err := schema.Create(ctx, "feed_posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("body").Default("")
		table.Boolean("pinned").Default(false)
		table.Boolean("published").Default(true)
		table.Boolean("notify_members").Default(false)
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "email_templates", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.String("subject")
		table.Text("body")
		table.Boolean("enabled").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "sent_emails", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("to_email")
		table.String("template_key").Default("")
		table.String("subject")
		table.Text("body")
		table.String("status").Default("queued")
		table.Text("error").Default("")
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()

		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "reminder_rules", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("kind")
		table.Integer("days").Default(14)
		table.Integer("drop_percent").Default(50)
		table.Integer("cooldown_days").Default(30)
		table.String("template_key")
		table.Boolean("active").Default(true)
		table.Timestamp("last_run_at").Nullable()
		table.Timestamps()

		table.Check("reminder_rules_kind_check", "kind in ('inactive','frequency_drop','expiring','trial_followup','birthday')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "reminder_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("reminder_rule_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Index("reminder_rule_id", "user_id", "created_at")
	})
}
