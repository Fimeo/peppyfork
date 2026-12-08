package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ClassLoad is one class held in the period: its place in the week and who came. Booked counts the
// bookings kept to the end, present and absent those the coach marked.
type ClassLoad struct {
	ClassID     int64  `json:"class_id"`
	ClassTypeID int64  `json:"class_type_id"`
	TypeName    string `json:"type_name"`
	TypeColor   string `json:"type_color"`
	CoachID     *int64 `json:"coach_id"`
	Weekday     int64  `json:"weekday"` // 1 = Monday … 7 = Sunday
	Slot        string `json:"slot"`    // "18:00"
	Hour        int64  `json:"hour"`
	Capacity    int64  `json:"capacity"`
	Booked      int64  `json:"booked"`
	Present     int64  `json:"present"`
	Absent      int64  `json:"absent"`
	LateCancels int64  `json:"late_cancels"`
}

// ClassLoads lists the classes of the period already started, the cancelled ones aside.
func ClassLoads(ctx context.Context, p Period, now time.Time) ([]ClassLoad, error) {
	loc, err := boxLocation(ctx)
	if err != nil {
		return nil, err
	}
	return db.Select[ClassLoad](ctx, `
		with x as (select ?::text as tz)
		select c.id as class_id, c.class_type_id, t.name as type_name, t.color as type_color, c.coach_id,
			extract(isodow from (c.starts_at at time zone 'UTC') at time zone x.tz)::bigint as weekday,
			to_char((c.starts_at at time zone 'UTC') at time zone x.tz, 'HH24:MI') as slot,
			extract(hour from (c.starts_at at time zone 'UTC') at time zone x.tz)::bigint as hour,
			c.capacity,
			count(b.id) filter (where b.status = 'booked') as booked,
			count(b.id) filter (where b.status = 'booked' and b.attendance = 'present') as present,
			count(b.id) filter (where b.status = 'booked' and b.attendance = 'absent') as absent,
			count(b.id) filter (where b.status = 'late_cancel') as late_cancels
		from classes c cross join x
		join class_types t on t.id = c.class_type_id
		left join bookings b on b.class_id = c.id
		where c.cancelled_at is null and c.starts_at >= ? and c.starts_at < ? and c.starts_at < ?
		group by c.id, t.name, t.color, x.tz
		order by c.starts_at`, loc.String(), p.From.In(loc).UTC(), p.Until.In(loc).UTC(), now.UTC())
}

// Load adds up classes: how full they were (booked against capacity) and how many of the
// booked came (present against booked).
type Load struct {
	Key           string  `json:"key"`
	Label         string  `json:"label"`
	Color         string  `json:"color,omitempty"`
	Weekday       int64   `json:"weekday,omitempty"`
	Hour          int64   `json:"hour,omitempty"`
	Classes       int64   `json:"classes"`
	Capacity      int64   `json:"capacity"`
	Booked        int64   `json:"booked"`
	Present       int64   `json:"present"`
	Absent        int64   `json:"absent"`
	LateCancels   int64   `json:"late_cancels"`
	FillPc        float64 `json:"fill_pc"`
	AttendancePc  float64 `json:"attendance_pc"`
	AverageBooked float64 `json:"average_booked"`
}

func (l *Load) add(c ClassLoad) {
	l.Classes++
	l.Capacity += c.Capacity
	l.Booked += c.Booked
	l.Present += c.Present
	l.Absent += c.Absent
	l.LateCancels += c.LateCancels
}

func (l *Load) finish() {
	l.FillPc = pc(l.Booked, l.Capacity)
	l.AttendancePc = pc(l.Present, l.Booked)
	if l.Classes > 0 {
		l.AverageBooked = round1(float64(l.Booked) / float64(l.Classes))
	}
}

func TotalLoad(classes []ClassLoad) Load {
	total := Load{Key: "all", Label: "Tous les cours"}
	for _, c := range classes {
		total.add(c)
	}
	total.finish()
	return total
}

// groupLoads adds the classes up by key, in the order sort gives.
func groupLoads(classes []ClassLoad, keyOf func(ClassLoad) Load, sort func(a, b Load) int) []Load {
	byKey := map[string]*Load{}
	for _, c := range classes {
		k := keyOf(c)
		l, ok := byKey[k.Key]
		if !ok {
			l = &k
			byKey[k.Key] = l
		}
		l.add(c)
	}
	out := make([]Load, 0, len(byKey))
	for _, l := range byKey {
		l.finish()
		out = append(out, *l)
	}
	slices.SortFunc(out, sort)
	return out
}

var weekdayNames = []string{"", "Lundi", "Mardi", "Mercredi", "Jeudi", "Vendredi", "Samedi", "Dimanche"}

// ClassStats is the classes of a period seen by type, time slot, weekday, hour of each weekday
// (the heatmap) and coach.
type ClassStats struct {
	Total     Load   `json:"total"`
	ByType    []Load `json:"by_type"`
	BySlot    []Load `json:"by_slot"`
	ByWeekday []Load `json:"by_weekday"`
	Heatmap   []Load `json:"heatmap"`
	ByCoach   []Load `json:"by_coach"`
}

func ClassBreakdown(ctx context.Context, classes []ClassLoad) (ClassStats, error) {
	byFill := func(a, b Load) int { return cmp.Or(cmp.Compare(b.FillPc, a.FillPc), cmp.Compare(a.Label, b.Label)) }
	stats := ClassStats{
		Total: TotalLoad(classes),
		ByType: groupLoads(classes, func(c ClassLoad) Load {
			return Load{Key: fmt.Sprint(c.ClassTypeID), Label: c.TypeName, Color: c.TypeColor}
		}, byFill),
		BySlot: groupLoads(classes, func(c ClassLoad) Load {
			return Load{Key: c.Slot, Label: c.Slot}
		}, func(a, b Load) int { return cmp.Compare(a.Key, b.Key) }),
		ByWeekday: groupLoads(classes, func(c ClassLoad) Load {
			return Load{Key: fmt.Sprint(c.Weekday), Label: weekdayNames[c.Weekday], Weekday: c.Weekday}
		}, func(a, b Load) int { return cmp.Compare(a.Weekday, b.Weekday) }),
		Heatmap: groupLoads(classes, func(c ClassLoad) Load {
			return Load{Key: fmt.Sprintf("%d-%02d", c.Weekday, c.Hour), Label: fmt.Sprintf("%s %dh", weekdayNames[c.Weekday], c.Hour),
				Weekday: c.Weekday, Hour: c.Hour}
		}, func(a, b Load) int { return cmp.Compare(a.Key, b.Key) }),
	}

	coaches, err := model.Query[models.User]().WhereRaw("id in (select coach_id from classes where coach_id is not null)").Get(ctx)
	if err != nil {
		return stats, err
	}
	names := map[int64]string{}
	colors := map[int64]string{}
	for _, c := range coaches {
		names[c.ID], colors[c.ID] = c.Name(), c.Color
	}
	stats.ByCoach = groupLoads(classes, func(c ClassLoad) Load {
		if c.CoachID == nil {
			return Load{Key: "none", Label: "Sans coach"}
		}
		return Load{Key: fmt.Sprint(*c.CoachID), Label: names[*c.CoachID], Color: colors[*c.CoachID]}
	}, byFill)
	return stats, nil
}
