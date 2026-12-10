package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Check-in had two switches, the feature and a setting: a box that had turned the setting off keeps
// check-in off through the feature, which is now the only switch.
func letTheCheckinFeatureAloneSwitchCheckin(ctx context.Context) error {
	if _, err := db.Exec(ctx, `update features set value = 'false', updated_at = now()
		where name = 'checkin' and scope in (select 'Box|' || id from box_settings where not checkin_enabled)`); err != nil {
		return err
	}
	// A box turning check-in on starts with the QR code, the way that needs no setup.
	for _, stmt := range []string{
		`update box_settings set checkin_qr = true where not checkin_qr and not checkin_geo`,
		`alter table box_settings drop column checkin_enabled`,
	} {
		if _, err := db.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}
