package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// boxTables hold a box's own data: each row belongs to one box, and only that box sees it.
// box_settings is the list of boxes itself; the framework's tables (sessions, cache, jobs,
// features…) are shared, their keys already tell boxes apart.
var boxTables = []string{
	"api_tokens", "audit_logs", "bookings", "class_types", "classes", "coach_time_entries",
	"email_templates", "exercises", "feed_posts", "invoice_sequences", "invoices", "login_codes",
	"media", "media_tags", "member_notes", "no_shows", "offers", "payments", "performances",
	"products", "promo_codes", "prospects", "reminder_logs", "reminder_rules", "sale_items", "sales",
	"schedule_templates", "sent_emails", "staff_tasks", "stock_movements", "subscriptions", "users",
	"workout_templates", "workouts",
}

// The current box is the connection's app.box_id, set by tenancy.Driver before each statement.
const currentBox = "nullif(current_setting('app.box_id', true), '')::bigint"

// shareTheDatabaseBetweenBoxes turns the single box installation into one database for every box:
// a box is reached by its slug (its subdomain), each row of its data carries its box_id, filled
// from the connection when a row is written, and row level security hides the other boxes' rows
// and refuses to write one, whatever the query. The existing data belongs to the first box.
func shareTheDatabaseBetweenBoxes(ctx context.Context) error {
	statements := []string{
		`alter table box_settings add column slug varchar(63)`,
		`update box_settings set slug = coalesce(nullif(trim(both '-' from lower(regexp_replace(
			translate(name, 'àâäéèêëîïôöùûüçÀÂÄÉÈÊËÎÏÔÖÙÛÜÇ', 'aaaeeeeiioouuucAAAEEEEIIOOUUUC'),
			'[^a-zA-Z0-9]+', '-', 'g'))), ''), 'box') ||
			case when id = (select min(id) from box_settings) then '' else '-' || id end`,
		`alter table box_settings alter column slug set not null`,
		`create unique index box_settings_slug_unique on box_settings (slug)`,
	}
	for _, table := range boxTables {
		if table != "invoices" && table != "invoice_sequences" {
			statements = append(statements,
				fmt.Sprintf(`alter table %s add column box_id bigint references box_settings (id) on delete cascade`, table),
				fmt.Sprintf(`update %s set box_id = (select min(id) from box_settings)`, table),
				fmt.Sprintf(`alter table %s alter column box_id set not null`, table),
				fmt.Sprintf(`create index %[1]s_box_id_index on %[1]s (box_id)`, table),
			)
		}
		statements = append(statements,
			fmt.Sprintf(`alter table %s alter column box_id set default %s`, table, currentBox),
			fmt.Sprintf(`alter table %s enable row level security`, table),
			fmt.Sprintf(`alter table %s force row level security`, table),
			fmt.Sprintf(`create policy box_isolation on %s using (box_id = %s)`, table, currentBox),
		)
	}
	// What was unique in the installation is unique in its box.
	statements = append(statements,
		`alter table users drop constraint users_email_unique`,
		`create unique index users_box_id_email_unique on users (box_id, email)`,
		`alter table email_templates drop constraint email_templates_key_unique`,
		`create unique index email_templates_box_id_key_unique on email_templates (box_id, key)`,
		`alter table exercises drop constraint exercises_name_unique`,
		`create unique index exercises_box_id_name_unique on exercises (box_id, name)`,
		`alter table promo_codes drop constraint promo_codes_code_unique`,
		`create unique index promo_codes_box_id_code_unique on promo_codes (box_id, code)`,
		`alter table staff_tasks drop constraint staff_tasks_auto_key_unique`,
		`create unique index staff_tasks_box_id_auto_key_unique on staff_tasks (box_id, auto_key)`,
		`drop index workouts_day_all_types_unique`,
		`create unique index workouts_day_all_types_unique on workouts (box_id, date) where class_id is null and class_type_id is null`,
	)
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}
