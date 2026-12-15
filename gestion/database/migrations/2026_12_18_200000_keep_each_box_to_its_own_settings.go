package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// keepEachBoxToItsOwnSettings puts box_settings under row level security too: a context that acts
// for a box sees and changes its own row only, so no query can read another box's settings. A
// context that acts for no box (finding the box of a request, the console, the scheduler) sees
// every box, as the list of boxes it is.
func keepEachBoxToItsOwnSettings(ctx context.Context) error {
	for _, statement := range []string{
		`alter table box_settings enable row level security`,
		`alter table box_settings force row level security`,
		`create policy box_isolation on box_settings using (` + currentBox + ` is null or id = ` + currentBox + `)`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}
