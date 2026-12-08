package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A member signed in to an outside interface, such as Peppy+, holds one token per device. Only its
// SHA-256 hash is kept, so a leaked database leaks no working token. They may sign in with a code
// sent by email or text message instead of their password: it lasts ten minutes, for a few tries...
func createAPITokensAndLoginCodes(ctx context.Context) error {
	err := schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("name").Length(100).Default("")
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "login_codes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("channel").Length(10)
		table.String("code_hash").Length(64)
		table.Integer("attempts").Default(0)
		table.Timestamp("expires_at")
		table.Timestamp("used_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "expires_at")
		table.Check("login_codes_channel_check", "channel in ('email','sms')")
	})
}
