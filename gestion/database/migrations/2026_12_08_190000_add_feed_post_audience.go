package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A feed post gets an audience: running subscriptions, the people booked on one class, every
// member account, or former members. Posts written before were emailed to every member account
// that isn't archived, so they default to "all" and keep doing so.
func addFeedPostAudience(ctx context.Context) error {
	return schema.Alter(ctx, "feed_posts", func(table *schema.Blueprint) {
		table.String("audience").Length(10).Default("all")
		table.ForeignID("class_id").Nullable().References("classes").NullOnDelete()
		table.Check("feed_posts_audience_check", "audience in ('active','class','all','former')")
	})
}
