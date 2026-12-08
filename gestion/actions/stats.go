package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Period is a span of the box's calendar, from From to Until excluded.
type Period struct {
	From  date.Date `json:"from"`
	Until date.Date `json:"until"`
}

func (p Period) Last() date.Date { return p.Until.AddDays(-1) }

func (p Period) Days() int { return p.From.DaysUntil(p.Until) }

// Upto is the last day of the period already lived: today for a period still running.
func (p Period) Upto(today date.Date) date.Date {
	if p.Last().After(today) {
		return today
	}
	return p.Last()
}

// Months lists the first day of every month the period touches.
func (p Period) Months() []date.Date {
	var months []date.Date
	for m := firstOf(p.From); m.Before(p.Until); m = m.AddMonths(1) {
		months = append(months, m)
	}
	return months
}

func firstOf(d date.Date) date.Date { return date.Date{Year: d.Year, Month: d.Month, Day: 1} }

// local reads a timestamp column, stored in UTC, as the box's wall clock time.
func local(column string) string {
	return "((" + column + " at time zone 'UTC') at time zone ?)"
}

// RevenueMonth is what was collected in a month, by what it paid for. The registration fee is
// the part of a formula's first payment the subscription was opened with.
type RevenueMonth struct {
	Month    string `json:"month"`
	Formulas int64  `json:"formulas"`
	Fees     int64  `json:"fees"`
	Dropins  int64  `json:"dropins"`
	Shop     int64  `json:"shop"`
	Other    int64  `json:"other"`
	Total    int64  `json:"total"`
}

func (r *RevenueMonth) add(o RevenueMonth) {
	r.Formulas += o.Formulas
	r.Fees += o.Fees
	r.Dropins += o.Dropins
	r.Shop += o.Shop
	r.Other += o.Other
	r.Total += o.Total
}

// Revenue totals the paid payments of each month of the period, a shop sale being collected with
// its payment. Months without any payment are listed at zero.
func Revenue(ctx context.Context, p Period) ([]RevenueMonth, error) {
	loc, err := boxLocation(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select[RevenueMonth](ctx, `
		select to_char(`+local("p.paid_at")+`, 'YYYY-MM') as month,
			coalesce(sum(p.amount_cents - coalesce(fee.cents, 0)) filter (where kind.name = 'formula'), 0) as formulas,
			coalesce(sum(fee.cents), 0) as fees,
			coalesce(sum(p.amount_cents) filter (where kind.name = 'dropin'), 0) as dropins,
			coalesce(sum(p.amount_cents) filter (where kind.name = 'shop'), 0) as shop,
			coalesce(sum(p.amount_cents) filter (where kind.name = 'other'), 0) as other,
			coalesce(sum(p.amount_cents), 0) as total
		from payments p
		left join subscriptions s on s.id = p.subscription_id
		left join offers o on o.id = s.offer_id
		cross join lateral (select case
			when p.sale_id is not null then 'shop'
			when p.booking_id is not null or o.kind in ('trial', 'dropin') then 'dropin'
			when p.subscription_id is not null then 'formula'
			else 'other' end as name) kind
		left join lateral (select least(s.registration_fee_cents, p.amount_cents) as cents
			where kind.name = 'formula' and s.registration_fee_cents > 0
				and p.id = (select min(f.id) from payments f where f.subscription_id = p.subscription_id)) fee on true
		where p.status = 'paid' and p.paid_at >= ? and p.paid_at < ?
		group by 1 order by 1`, loc.String(), p.From.In(loc).UTC(), p.Until.In(loc).UTC())
	if err != nil {
		return nil, err
	}
	byMonth := map[string]RevenueMonth{}
	for _, r := range rows {
		byMonth[r.Month] = r
	}
	months := []RevenueMonth{}
	for _, m := range p.Months() {
		key := m.Format("2006-01")
		row := byMonth[key]
		row.Month = key
		months = append(months, row)
	}
	return months, nil
}

// ForecastMonth is what the box expects to collect in a coming month: the dues of its running
// memberships, and the payments already issued and not yet paid.
type ForecastMonth struct {
	Month     string `json:"month"`
	Scheduled int64  `json:"scheduled"`
	Pending   int64  `json:"pending"`
	Total     int64  `json:"total"`
}

// Forecast projects the monthly dues of the running memberships, from tomorrow to the end of the
// months-th month after today's, on the days BillMemberships (or the payment provider) bills them.
// A due falls only while the membership runs: not after its end date (a resiliation sets it), not
// during a pause. Cards, trials and drop-ins are paid once and bring nothing more. Today's dues are
// already issued, and counted with the pending payments due from today.
func Forecast(ctx context.Context, today date.Date, months int) ([]ForecastMonth, error) {
	last := firstOf(today).AddMonths(months + 1).AddDays(-1)
	out := []ForecastMonth{}
	index := map[string]int{}
	for m := firstOf(today); !m.After(last); m = m.AddMonths(1) {
		index[m.Format("2006-01")] = len(out)
		out = append(out, ForecastMonth{Month: m.Format("2006-01")})
	}

	subs, err := model.Query[models.Subscription]().With("offer").
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue, models.Paused}).
		WhereGt("price_cents", 0).
		WhereRaw("offer_id in (select id from offers where kind = 'membership')").
		WhereRaw("(end_date is null or end_date > ?)", today).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, sub := range subs {
		for day := today.AddDays(1); !day.After(last); day = day.AddDays(1) {
			if sub.EndDate != nil && day.After(*sub.EndDate) {
				break
			}
			if pausedOn(sub, day) || !dueOn(sub, day) {
				continue
			}
			out[index[day.Format("2006-01")]].Scheduled += sub.PriceCents
		}
	}

	pending, err := db.Select[struct {
		Month string `json:"month"`
		Cents int64  `json:"cents"`
	}](ctx, `select to_char(due_date, 'YYYY-MM') as month, sum(amount_cents)::bigint as cents from payments
		where status = 'pending' and due_date >= ? and due_date <= ? group by 1`, today, last)
	if err != nil {
		return nil, err
	}
	for _, p := range pending {
		out[index[p.Month]].Pending += p.Cents
	}
	for i := range out {
		out[i].Total = out[i].Scheduled + out[i].Pending
	}
	return out, nil
}

func pausedOn(sub models.Subscription, day date.Date) bool {
	return sub.PausedFrom != nil && sub.PausedUntil != nil && !day.Before(*sub.PausedFrom) && !day.After(*sub.PausedUntil)
}

// recurringOn selects the memberships billed on day ?: started, not ended, not paused, and paid
// for (a membership waiting for its online payment is not). Each is billed monthly, so its own
// price (a custom one included) is its share of the monthly recurring revenue.
const recurringOn = `select s.user_id, s.price_cents from subscriptions s join offers o on o.id = s.offer_id
	where o.kind = 'membership' and s.status <> 'pending' and s.start_date <= d.day
		and (s.end_date is null or s.end_date >= d.day)
		and not (s.paused_from is not null and s.paused_until is not null and d.day between s.paused_from and s.paused_until)`

// MRRPoint is the monthly recurring revenue on a day, and the members paying it.
type MRRPoint struct {
	Day     date.Date `json:"day"`
	MRR     int64     `json:"mrr"`
	Payers  int64     `json:"payers"`
	Members int64     `json:"members"`
}

// MRR measures the monthly recurring revenue on each of days, with the active members of that day.
// A pause is known only while it is planned or running: once over, the subscription forgets it.
func MRR(ctx context.Context, days []date.Date) ([]MRRPoint, error) {
	if len(days) == 0 {
		return []MRRPoint{}, nil
	}
	values, args := "", []any{}
	for i, d := range days {
		if i > 0 {
			values += ", "
		}
		values += "(?::date)"
		args = append(args, d)
	}
	return db.Select[MRRPoint](ctx, `
		with d(day) as (values `+values+`), `+memberSpans+`
		select d.day,
			(select coalesce(sum(r.price_cents), 0) from (`+recurringOn+`) r)::bigint as mrr,
			(select count(distinct r.user_id) from (`+recurringOn+`) r)::bigint as payers,
			(select count(*) from spans where spans.first_day <= d.day and spans.last_day >= d.day)::bigint as members
		from d order by d.day`, args...)
}

// MonthEnds is the last day of each month of the period, today for the running month.
func MonthEnds(p Period, today date.Date) []date.Date {
	var days []date.Date
	for _, m := range p.Months() {
		end := m.AddMonths(1).AddDays(-1)
		if end.After(today) {
			end = today
		}
		if m.After(today) {
			break
		}
		days = append(days, end)
	}
	return days
}

// Summary is the period at a glance, to compare with the one before.
type Summary struct {
	Revenue         int64   `json:"revenue"`
	RevenueNoShop   int64   `json:"revenue_no_shop"`
	MRR             int64   `json:"mrr"`
	ARPU            int64   `json:"arpu"`
	ActiveStart     int64   `json:"active_start"`
	ActiveEnd       int64   `json:"active_end"`
	New             int64   `json:"new"`
	Lost            int64   `json:"lost"`
	ChurnPc         float64 `json:"churn_pc"`
	RetentionPc     float64 `json:"retention_pc"`
	FillPc          float64 `json:"fill_pc"`
	AttendancePc    float64 `json:"attendance_pc"`
	Classes         int64   `json:"classes"`
	Visits          int64   `json:"visits"`
	SessionsPerWeek float64 `json:"sessions_per_week"`
}

// Summarize measures the period up to today: collected revenue, MRR at its end, the member flow
// and the classes. ARPU is what members paid (the shop aside) per average active member and per
// month of the period lived so far.
func Summarize(ctx context.Context, p Period, today date.Date, now time.Time) (Summary, error) {
	var s Summary
	revenue, err := Revenue(ctx, p)
	if err != nil {
		return s, err
	}
	var total RevenueMonth
	for _, r := range revenue {
		total.add(r)
	}
	s.Revenue, s.RevenueNoShop = total.Total, total.Total-total.Shop

	flow, err := Flow(ctx, p, today)
	if err != nil {
		return s, err
	}
	s.ActiveStart, s.ActiveEnd, s.New, s.Lost = flow.ActiveStart, flow.ActiveEnd, flow.New, flow.Lost
	s.ChurnPc, s.RetentionPc = flow.ChurnPc(), flow.RetentionPc()

	if !p.From.After(today) {
		mrr, err := MRR(ctx, []date.Date{p.Upto(today)})
		if err != nil {
			return s, err
		}
		s.MRR = mrr[0].MRR
	}
	if average := float64(s.ActiveStart+s.ActiveEnd) / 2; average > 0 {
		months := float64(p.From.DaysUntil(p.Upto(today))+1) / (365.25 / 12)
		s.ARPU = int64(float64(s.RevenueNoShop) / average / months)
	}

	classes, err := ClassLoads(ctx, p, now)
	if err != nil {
		return s, err
	}
	all := TotalLoad(classes)
	s.Classes, s.FillPc, s.AttendancePc = all.Classes, all.FillPc, all.AttendancePc

	attendance, err := Attendance(ctx, p, today, now)
	if err != nil {
		return s, err
	}
	var weekly float64
	for _, a := range attendance {
		s.Visits += a.Visits
		weekly += a.PerWeek
	}
	if len(attendance) > 0 {
		s.SessionsPerWeek = round1(weekly / float64(len(attendance)))
	}
	return s, nil
}

func pc(part, whole int64) float64 {
	if whole == 0 {
		return 0
	}
	return round1(float64(part) * 100 / float64(whole))
}

func round1(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

func boxLocation(ctx context.Context) (*time.Location, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	return box.Location(), nil
}

// StatsReport is everything the statistics page shows for a period, compared with the previous one.
type StatsReport struct {
	Period     Period             `json:"period"`
	Previous   Period             `json:"previous"`
	Chart      Period             `json:"chart"`
	Summary    Summary            `json:"summary"`
	Before     Summary            `json:"before"`
	Revenue    []RevenueMonth     `json:"revenue"`
	Forecast   []ForecastMonth    `json:"forecast"`
	MRR        []MRRPoint         `json:"mrr"`
	Members    []MemberMonth      `json:"members"`
	Departures []Departure        `json:"departures"`
	Classes    ClassStats         `json:"classes"`
	Attendance []MemberAttendance `json:"attendance"`
	Inactive   []InactiveMember   `json:"inactive"`
}

// ChartPeriod is the months the charts show: those of the period, and at least the six months
// up to its end, so a single month still has a trend to read.
func ChartPeriod(p Period) Period {
	end := firstOf(p.Last()).AddMonths(1)
	from := firstOf(p.From)
	if earliest := end.AddMonths(-6); earliest.Before(from) {
		from = earliest
	}
	return Period{From: from, Until: end}
}

// Statistics builds the report of period p, compared with prev.
func Statistics(ctx context.Context, p, prev Period, today date.Date, now time.Time) (StatsReport, error) {
	r := StatsReport{Period: p, Previous: prev, Chart: ChartPeriod(p)}
	var err error
	if r.Summary, err = Summarize(ctx, p, today, now); err != nil {
		return r, err
	}
	if r.Before, err = Summarize(ctx, prev, today, now); err != nil {
		return r, err
	}
	if r.Revenue, err = Revenue(ctx, r.Chart); err != nil {
		return r, err
	}
	if r.Forecast, err = Forecast(ctx, today, 3); err != nil {
		return r, err
	}
	if r.MRR, err = MRR(ctx, MonthEnds(r.Chart, today)); err != nil {
		return r, err
	}
	if r.Members, err = MemberMonths(ctx, r.Chart, today); err != nil {
		return r, err
	}
	if r.Departures, err = Departures(ctx, today, 30); err != nil {
		return r, err
	}
	classes, err := ClassLoads(ctx, p, now)
	if err != nil {
		return r, err
	}
	if r.Classes, err = ClassBreakdown(ctx, classes); err != nil {
		return r, err
	}
	if r.Attendance, err = Attendance(ctx, p, today, now); err != nil {
		return r, err
	}
	r.Inactive, err = Inactive(ctx, today, now, 14)
	return r, err
}
