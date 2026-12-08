package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The team keeps notes on a member's file: an injury, a goal, a word from the desk. A note is for
// the whole team or for the managers only, and a pinned one follows the member to their classes...
func createMemberNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "member_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("member_id").References("users").CascadeOnDelete()
		table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
		table.Text("body")
		table.Boolean("pinned").Default(false)
		table.String("visibility").Length(10).Default("team")
		table.Timestamps()

		table.Index("member_id", "pinned")
		table.Check("member_notes_visibility_check", "visibility in ('team','managers')")
	})
}
