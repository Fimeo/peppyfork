package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/feature"
)

// The box's optional features are flags stored per box in the features table. Boxes that already
// run keep every feature they had; a new box starts with the core alone...
func createFeaturesTable(ctx context.Context) error {
	if err := feature.CreateTable(ctx); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `insert into features (name, scope, value, created_at, updated_at)
		select f.name, 'Box|' || b.id, 'true', now(), now()
		from box_settings b cross join unnest(array[
			'programming','performances','checkin','gallery','feed','shop','online_sales','prospects',
			'invoices','dunning','no_shows','member_notes','tasks','statistics','reminders','time_tracking',
			'member_api','login_codes'
		]) as f(name)
		on conflict (name, scope) do nothing`)
	return err
}
