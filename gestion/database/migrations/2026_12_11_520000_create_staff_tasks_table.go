package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The team's to-do list: a task may be given to someone and be about a member. The ones the box
// creates on its own carry a key, so that each is created only once...
func createStaffTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "staff_tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("description").Default("")
		table.Date("due_on").Nullable()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("member_id").Nullable().References("users").CascadeOnDelete()
		table.String("status").Length(10).Default("todo")
		table.Timestamp("done_at").Nullable()
		table.ForeignID("done_by_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.String("auto_key").Nullable()
		table.Timestamps()

		table.Unique("auto_key")
		table.Index("status", "due_on")
		table.Index("assignee_id", "status")
		table.Index("member_id")
		table.Check("staff_tasks_status_check", "status in ('todo','done')")
	})
}
