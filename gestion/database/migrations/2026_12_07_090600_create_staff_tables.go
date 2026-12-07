package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStaffTables(ctx context.Context) error {
	err := schema.Create(ctx, "coach_time_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("coach_id").References("users").CascadeOnDelete()
		table.Date("date")
		table.Integer("minutes")
		table.String("kind").Default("other")
		table.Text("note").Default("")
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("coach_id", "date")
		table.Check("coach_time_entries_minutes_check", "minutes > 0")
		table.Check("coach_time_entries_kind_check", "kind in ('admin','cleaning','event','training','personal','other')")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action")
		table.String("entity_type")
		table.BigInteger("entity_id").Nullable()
		table.Text("summary").Default("")
		table.JSONB("changes").Nullable()
		table.Timestamps()

		table.Index("created_at")
		table.Index("entity_type", "entity_id")
	})
}
