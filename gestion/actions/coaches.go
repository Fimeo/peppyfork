package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CoachHours struct {
	Coach         models.User `json:"coach"`
	Classes       int64       `json:"classes"`
	ClassMinutes  int64       `json:"class_minutes"`
	OtherMinutes  int64       `json:"other_minutes"`
	TotalMinutes  int64       `json:"total_minutes"`
	AmountCents   int64       `json:"amount_cents"`
	Attendees     int64       `json:"attendees"`
	AverageFillPc int64       `json:"average_fill_pc"`
}

type classLoad struct {
	CoachID  int64 `json:"coach_id"`
	Classes  int64 `json:"classes"`
	Minutes  int64 `json:"minutes"`
	Attended int64 `json:"attended"`
	Capacity int64 `json:"capacity"`
}

// HoursReport totals, per coach, the classes they led or assisted and their other logged hours
// between from (included) and to (excluded)...
func HoursReport(ctx context.Context, from, to time.Time, coachID int64) ([]CoachHours, error) {
	q := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("first_name")
	if coachID != 0 {
		q = q.WhereEq("id", coachID)
	}
	coaches, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}

	loads, err := db.Select[classLoad](ctx, `
		select x.coach_id, count(*) as classes,
			sum(extract(epoch from (c.ends_at - c.starts_at)) / 60)::bigint as minutes,
			sum((select count(*) from bookings b where b.class_id = c.id and b.status = 'booked'))::bigint as attended,
			sum(c.capacity)::bigint as capacity
		from classes c
		cross join lateral (values (c.coach_id), (c.assistant_id)) as x(coach_id)
		where x.coach_id is not null and c.cancelled_at is null and c.starts_at >= ? and c.starts_at < ? and c.starts_at < ?
		group by x.coach_id`, from, to, date.Now(ctx))
	if err != nil {
		return nil, err
	}
	other, err := db.Select[struct {
		CoachID int64 `json:"coach_id"`
		Minutes int64 `json:"minutes"`
	}](ctx, `select coach_id, sum(minutes)::bigint as minutes from coach_time_entries where date >= ? and date < ? group by coach_id`,
		date.Of(from), date.Of(to))
	if err != nil {
		return nil, err
	}

	report := make([]CoachHours, 0, len(coaches))
	for _, coach := range coaches {
		row := CoachHours{Coach: coach}
		for _, l := range loads {
			if l.CoachID == coach.ID {
				row.Classes, row.ClassMinutes, row.Attendees = l.Classes, l.Minutes, l.Attended
				if l.Capacity > 0 {
					row.AverageFillPc = l.Attended * 100 / l.Capacity
				}
			}
		}
		for _, o := range other {
			if o.CoachID == coach.ID {
				row.OtherMinutes = o.Minutes
			}
		}
		row.TotalMinutes = row.ClassMinutes + row.OtherMinutes
		row.AmountCents = row.TotalMinutes * coach.HourlyRateCents / 60
		if coachID == 0 && row.TotalMinutes == 0 && coach.Role != models.Coach {
			continue
		}
		report = append(report, row)
	}
	return report, nil
}
