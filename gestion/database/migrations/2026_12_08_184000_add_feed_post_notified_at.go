package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// A post is emailed to the members once: unpublishing and publishing it again, or a broadcast
// queued twice, must not send it a second time. Posts already announced count as sent.
func addFeedPostNotifiedAt(ctx context.Context) error {
	err := schema.Alter(ctx, "feed_posts", func(table *schema.Blueprint) {
		table.Timestamp("notified_at").Nullable()
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `update feed_posts set notified_at = created_at where published and notify_members`)
	return err
}
