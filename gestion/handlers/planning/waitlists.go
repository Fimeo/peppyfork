package planning

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

func waitlistCounts(ctx context.Context, monday date.Date, loc *time.Location) (map[string]int64, error) {
	rows, err := db.Select[struct {
		ClassID int64 `json:"class_id"`
		Count   int64 `json:"count"`
	}](ctx, `select b.class_id, count(*) as count from bookings b join classes c on c.id = b.class_id
		where b.status = 'waitlist' and c.starts_at >= ? and c.starts_at < ? group by b.class_id`,
		monday.In(loc), monday.AddDays(7).In(loc))
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[strconv.FormatInt(row.ClassID, 10)] = row.Count
	}
	return counts, nil
}
