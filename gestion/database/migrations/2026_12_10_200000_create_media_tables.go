package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Photos belong to a day's WOD (a movement demo, the whiteboard) or to a class (taken during the
// session, by the team or the members who came). Their kind leaves room for videos one day.
// Their day and class type are copied on them for the galleries, and the people in them may be
// tagged, unless they asked not to be.
func createMediaTables(ctx context.Context) error {
	err := schema.Create(ctx, "media", func(table *schema.Blueprint) {
		table.ID()
		table.String("kind").Length(10).Default("photo")
		table.String("path")
		table.String("thumb_path").Default("")
		table.String("mime").Length(100)
		table.BigInteger("size")
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
		table.Text("caption").Default("")
		table.ForeignID("uploaded_by_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("workout_id").Nullable().References("workouts").CascadeOnDelete()
		table.ForeignID("class_id").Nullable().References("classes").CascadeOnDelete()
		table.Date("date")
		table.ForeignID("class_type_id").Nullable().References("class_types").NullOnDelete()
		table.String("visibility").Length(10).Default("members")
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("class_id", "position")
		table.Index("workout_id", "position")
		table.Index("date", "class_type_id")
		table.Check("media_kind_check", "kind in ('photo')")
		table.Check("media_visibility_check", "visibility in ('members','staff')")
		table.Check("media_owner_check", "(workout_id is null) <> (class_id is null)")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "media_tags", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("media_id").References("media").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("tagged_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("media_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("photo_tags_refused").Default(false)
	})
	if err != nil {
		return err
	}

	// Being told of a tag stays off until the box turns it on...
	if _, err := db.Exec(ctx, `update box_settings set notifications = notifications || '{"media_tagged":false}'::jsonb`); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `alter table box_settings alter column notifications set default
		'{"booking_confirmation":true,"booking_cancelled":true,"waitlist_promoted":true,"class_cancelled":true,"class_moved":true,"subscription_expiry":true,"payment_failed":true,"new_feed_post":true,"welcome":true,"low_stock_alert":true,"media_tagged":false}'::jsonb`)
	return err
}
