package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Payments get the constraints their idempotency relies on, foreign keys get the indexes their
// queries need, and enum-like columns get the checks the other tables already have...
func tightenPaymentsAndIndexes(ctx context.Context) error {
	statements := []string{
		`create unique index payments_stripe_ref_unique on payments (stripe_ref) where stripe_ref <> ''`,
		`create unique index payments_subscription_due_date_unique on payments (subscription_id, due_date) where due_date is not null`,
		`update payments set sale_id = null where sale_id is not null and sale_id not in (select id from sales)`,
		`update payments set booking_id = null where booking_id is not null and booking_id not in (select id from bookings)`,
		`alter table payments add constraint payments_sale_id_foreign foreign key (sale_id) references sales (id) on delete set null`,
		`alter table payments add constraint payments_booking_id_foreign foreign key (booking_id) references bookings (id) on delete set null`,
		`create index payments_user_id_index on payments (user_id)`,
		`create index payments_subscription_id_status_index on payments (subscription_id, status)`,
		`create index payments_status_paid_at_index on payments (status, paid_at)`,
		`create index sale_items_sale_id_index on sale_items (sale_id)`,
		`create index classes_coach_id_starts_at_index on classes (coach_id, starts_at)`,
		`create index bookings_subscription_id_index on bookings (subscription_id)`,
		`create index sent_emails_user_id_index on sent_emails (user_id)`,
		`alter table workouts add constraint workouts_visibility_check check (visibility in ('draft','coaches','members'))`,
		`alter table offers add constraint offers_quota_period_check check (quota_period in ('week','month'))`,
		`alter table box_settings add constraint box_settings_wod_reveal_check check (wod_reveal in ('immediate','day_before','same_day'))`,
		`alter table box_settings add constraint box_settings_planning_publication_check check (planning_publication in ('rolling','weekly'))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
