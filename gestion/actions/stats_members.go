package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// memberGraceDays is how long a member may go without a formula and still count as renewing: a
// new card bought a few days after the last one ran out is not a departure.
const memberGraceDays = 7

// memberSpans are the stretches during which each member held a membership or a card, the
// subscriptions that follow each other within the grace days merged into one. A member is
// active on the days of a span, arrives on its first day and leaves the day after its last.
// Trials and drop-ins are prospects, not members.
var memberSpans = fmt.Sprintf(`member_subs as (
		select s.user_id, s.start_date, coalesce(s.end_date, 'infinity'::date) as end_date
		from subscriptions s join offers o on o.id = s.offer_id join users u on u.id = s.user_id
		where u.role = 'member' and o.kind in ('membership', 'pack') and s.status <> 'pending'
			and (s.end_date is null or s.end_date >= s.start_date)
	), member_runs as (
		select *, max(end_date) over (partition by user_id order by start_date, end_date
			rows between unbounded preceding and 1 preceding) as prev_end
		from member_subs
	), member_islands as (
		select *, sum(case when prev_end is null or start_date > prev_end + %d then 1 else 0 end)
			over (partition by user_id order by start_date, end_date) as island
		from member_runs
	), spans as (
		select user_id, min(start_date) as first_day, max(end_date) as last_day
		from member_islands group by user_id, island
	)`, memberGraceDays+1)

// MemberFlow is how the members moved over a period: active the day before it starts and on its
// last day lived, arrived (first formula, or back after a break) and left during it.
type MemberFlow struct {
	ActiveStart int64 `json:"active_start"`
	ActiveEnd   int64 `json:"active_end"`
	New         int64 `json:"new"`
	Lost        int64 `json:"lost"`
	Retained    int64 `json:"retained"`
}

// ChurnPc is the share of the members active at the start who left during the period.
func (f MemberFlow) ChurnPc() float64 { return pc(f.Lost, f.ActiveStart) }

// RetentionPc is the share of the members active at the start still active at the end.
func (f MemberFlow) RetentionPc() float64 { return pc(f.Retained, f.ActiveStart) }

// Flow measures the period up to today. A departure is counted the day after the member's
// last covered day, so a formula ending on the 31st counts in the next month.
func Flow(ctx context.Context, p Period, today date.Date) (MemberFlow, error) {
	var f MemberFlow
	if p.From.After(today) {
		return f, nil
	}
	err := db.SelectOneInto(ctx, &f, `
		with x as (select ?::date as from_day, ?::date as start_day, ?::date as upto), `+memberSpans+`
		select
			count(*) filter (where first_day <= start_day and last_day >= start_day) as active_start,
			count(*) filter (where first_day <= upto and last_day >= upto) as active_end,
			count(*) filter (where first_day between from_day and upto) as new,
			count(*) filter (where last_day + 1 between from_day and upto) as lost,
			count(*) filter (where first_day <= start_day and last_day >= upto) as retained
		from spans cross join x`, p.From, p.From.AddDays(-1), p.Upto(today))
	return f, err
}

// MemberMonth is a month of the member chart: active at its end, arrived and left during it.
type MemberMonth struct {
	Month  date.Date `json:"month"`
	Active int64     `json:"active"`
	New    int64     `json:"new"`
	Lost   int64     `json:"lost"`
}

// MemberMonths follows the members month by month over the period, up to today.
func MemberMonths(ctx context.Context, p Period, today date.Date) ([]MemberMonth, error) {
	values, args := "", []any{}
	for _, m := range p.Months() {
		if m.After(today) {
			break
		}
		upto := m.AddMonths(1).AddDays(-1)
		if upto.After(today) {
			upto = today
		}
		if values != "" {
			values += ", "
		}
		values += "(?::date, ?::date)"
		args = append(args, m, upto)
	}
	if values == "" {
		return []MemberMonth{}, nil
	}
	return db.Select[MemberMonth](ctx, `
		with m(month, upto) as (values `+values+`), `+memberSpans+`
		select m.month,
			(select count(*) from spans where first_day <= m.upto and last_day >= m.upto) as active,
			(select count(*) from spans where first_day between m.month and m.upto) as new,
			(select count(*) from spans where last_day + 1 between m.month and m.upto) as lost
		from m order by m.month`, args...)
}

// Departure is a member whose formulas all end soon, with nothing booked to follow.
type Departure struct {
	UserID      int64     `json:"user_id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	LastDay     date.Date `json:"last_day"`
	Offer       string    `json:"offer"`
	Kind        string    `json:"kind"`
	Resiliated  bool      `json:"resiliated"`
	PaymentLate bool      `json:"payment_late"`
}

// Departures lists the members whose last covered day falls in the days from today.
func Departures(ctx context.Context, today date.Date, days int) ([]Departure, error) {
	return db.Select[Departure](ctx, `
		with `+memberSpans+`
		select sp.user_id, u.first_name, u.last_name, sp.last_day, o.name as offer, o.kind,
			s.cancelled_at is not null as resiliated, s.status = 'past_due' as payment_late
		from spans sp join users u on u.id = sp.user_id
		join lateral (select * from subscriptions s2 where s2.user_id = sp.user_id and s2.end_date = sp.last_day
			and s2.status <> 'pending' order by s2.id desc limit 1) s on true
		join offers o on o.id = s.offer_id
		where sp.last_day >= ? and sp.last_day < ?
		order by sp.last_day, u.last_name`, today, today.AddDays(days))
}

// MemberAttendance is how often an active member came during the period.
type MemberAttendance struct {
	UserID    int64      `json:"user_id"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Offer     string     `json:"offer"`
	Since     date.Date  `json:"since"`
	Visits    int64      `json:"visits"`
	PerWeek   float64    `json:"per_week"`
	LastVisit *time.Time `json:"last_visit"`
}

// visited keeps the bookings of a member who came: booked, and not marked absent (a class
// nobody took the attendance of counts as attended, as the reminders count it).
const visited = `b.status = 'booked' and b.attendance is distinct from 'absent'`

// Attendance gives each member active on the period's last day lived their visits to the
// classes held in the period, and their average per week since the period (or their
// membership, if later) started.
func Attendance(ctx context.Context, p Period, today date.Date, now time.Time) ([]MemberAttendance, error) {
	if p.From.After(today) {
		return []MemberAttendance{}, nil
	}
	loc, err := boxLocation(ctx)
	if err != nil {
		return nil, err
	}
	upto := p.Upto(today)
	rows, err := db.Select[MemberAttendance](ctx, `
		with x as (select ?::date as from_day, ?::date as upto, ?::timestamp as from_at, ?::timestamp as until_at, ?::timestamp as now_at), `+memberSpans+`
		select sp.user_id, u.first_name, u.last_name, greatest(sp.first_day, x.from_day) as since,
			coalesce((select o.name from subscriptions s join offers o on o.id = s.offer_id
				where s.user_id = sp.user_id and s.status <> 'pending' and s.start_date <= x.upto
				order by s.start_date desc, s.id desc limit 1), '') as offer,
			(select count(*) from bookings b join classes c on c.id = b.class_id
				where b.user_id = sp.user_id and `+visited+` and c.cancelled_at is null
					and c.starts_at >= x.from_at and c.starts_at < x.until_at and c.starts_at < x.now_at
					and `+local("c.starts_at")+`::date >= sp.first_day) as visits,
			(select max(c.starts_at) from bookings b join classes c on c.id = b.class_id
				where b.user_id = sp.user_id and `+visited+` and c.cancelled_at is null and c.starts_at < x.now_at) as last_visit
		from spans sp cross join x join users u on u.id = sp.user_id
		where sp.first_day <= x.upto and sp.last_day >= x.upto
		order by u.last_name, u.first_name`,
		p.From, upto, p.From.In(loc).UTC(), p.Until.In(loc).UTC(), now.UTC(), loc.String())
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		weeks := float64(r.Since.DaysUntil(upto)+1) / 7
		rows[i].PerWeek = round1(float64(r.Visits) / max(weeks, 1))
		if rows[i].LastVisit != nil {
			rows[i].LastVisit = new(rows[i].LastVisit.UTC())
		}
	}
	return rows, nil
}

// InactiveMember is a member with a running formula who has not come for a while.
type InactiveMember struct {
	UserID    int64      `json:"user_id"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Offer     string     `json:"offer"`
	LastVisit *time.Time `json:"last_visit"`
	Days      *int64     `json:"days"`
}

// Inactive lists the members with a running (not paused) membership or card who have not come
// for days days, or never came in the days since they joined. The longest absences come first.
func Inactive(ctx context.Context, today date.Date, now time.Time, days int) ([]InactiveMember, error) {
	cut := now.AddDate(0, 0, -days).UTC()
	rows, err := db.Select[InactiveMember](ctx, `
		with x as (select ?::date as today, ?::timestamp as now_at, ?::timestamp as cut_at, ?::date as joined_before), `+memberSpans+`
		select u.id as user_id, u.first_name, u.last_name, cur.name as offer, lv.last_visit
		from spans sp cross join x join users u on u.id = sp.user_id
		join lateral (select o.name from subscriptions s join offers o on o.id = s.offer_id
			where s.user_id = sp.user_id and o.kind in ('membership', 'pack') and s.status in ('active', 'past_due')
				and s.start_date <= x.today and (s.end_date is null or s.end_date >= x.today)
				and not (s.paused_from is not null and s.paused_until is not null and x.today between s.paused_from and s.paused_until)
			order by s.start_date desc limit 1) cur on true
		left join lateral (select max(c.starts_at) as last_visit from bookings b join classes c on c.id = b.class_id
			where b.user_id = sp.user_id and `+visited+` and c.cancelled_at is null and c.starts_at < x.now_at) lv on true
		where u.status = 'active' and sp.first_day <= x.today and sp.last_day >= x.today
			and (lv.last_visit < x.cut_at or (lv.last_visit is null and sp.first_day <= x.joined_before))
		order by lv.last_visit nulls first, u.last_name`, today, now.UTC(), cut, today.AddDays(-days))
	if err != nil {
		return nil, err
	}
	for i, r := range rows {
		if r.LastVisit != nil {
			at := r.LastVisit.UTC()
			rows[i].LastVisit = &at
			rows[i].Days = new(int64(now.Sub(at).Hours() / 24))
		}
	}
	return rows, nil
}
