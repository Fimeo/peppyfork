package dashboard

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Stats struct {
	ActiveMembers    int64 `json:"active_members"`
	NewMembers       int64 `json:"new_members"`
	RevenueMonth     int64 `json:"revenue_month"`
	RevenueLastMonth int64 `json:"revenue_last_month"`
	PendingAmount    int64 `json:"pending_amount"`
	PendingCount     int64 `json:"pending_count"`
	FailedCount      int64 `json:"failed_count"`
	FillRateWeek     int64 `json:"fill_rate_week"`
	VisitsWeek       int64 `json:"visits_week"`
	InactiveMembers  int64 `json:"inactive_members"`
	ShopMonth        int64 `json:"shop_month"`
	MRR              int64 `json:"mrr"`
	Departures       int64 `json:"departures"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r).In(box.Location())
	dayStart := date.StartOfDay(now)

	today, err := model.Query[models.Class]().With("class_type", "coach").
		WithCountQuery("bookings", booked).
		WhereGe("starts_at", dayStart).WhereLt("starts_at", dayStart.AddDate(0, 0, 1)).
		OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range today {
		today[i].Coach = today[i].Coach.Card()
	}

	props := inertia.Props{"today": today, "now": now}

	if !user.IsAdmin() {
		monthStart := date.FirstOfMonth(dayStart)
		hours, err := actions.HoursReport(r, monthStart, monthStart.AddDate(0, 1, 0), user.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["hours"] = hours
		return inertia.Render("Dashboard", props)
	}

	stats, err := cache.Remember(r, "dashboard:stats", time.Minute, func(ctx context.Context) (Stats, error) {
		return computeStats(ctx, now)
	})
	if err != nil {
		return web.Fail(err)
	}
	expiring, err := model.Query[models.Subscription]().With("user", "offer").
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue}).
		WhereBetween("end_date", date.Of(now), date.Of(now).AddDays(14)).
		OrderBy("end_date").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lowStock, err := model.Query[models.Product]().WhereEq("active", true).WhereEq("track_stock", true).
		WhereColumn("stock", "<=", "low_stock_threshold").OrderBy("stock").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	activity, err := model.Query[models.AuditLog]().With("actor").Latest("id").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props["stats"] = stats
	props["expiring"] = expiring
	props["lowStock"] = lowStock
	props["activity"] = activity

	return inertia.Render("Dashboard", props)
}

func booked(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
	return q.WhereEq("status", models.Booked)
}

func computeStats(ctx context.Context, now time.Time) (Stats, error) {
	var s Stats
	monthStart := date.FirstOfMonth(date.StartOfDay(now))
	weekStart := date.StartOfWeek(now)

	err := db.SelectOneInto(ctx, &s, `
		select
			(select count(distinct s.user_id) from subscriptions s join users u on u.id = s.user_id
				where s.status in ('active','past_due','paused') and u.status = 'active') as active_members,
			(select count(*) from users where role = 'member' and created_at >= ?) as new_members,
			(select coalesce(sum(amount_cents),0) from payments where status = 'paid' and paid_at >= ?) as revenue_month,
			(select coalesce(sum(amount_cents),0) from payments where status = 'paid' and paid_at >= ? and paid_at < ?) as revenue_last_month,
			(select coalesce(sum(amount_cents),0) from payments where status = 'pending') as pending_amount,
			(select count(*) from payments where status = 'pending') as pending_count,
			(select count(*) from payments where status = 'failed') as failed_count,
			(select coalesce(sum(total_cents),0) from sales where status = 'paid' and created_at >= ?) as shop_month,
			(select count(*) from bookings b join classes c on c.id = b.class_id
				where b.status = 'booked' and c.cancelled_at is null and c.starts_at >= ? and c.starts_at < ?) as visits_week,
			(select coalesce(100 * sum((select count(*) from bookings b where b.class_id = c.id and b.status = 'booked')) / nullif(sum(c.capacity),0), 0)::bigint
				from classes c where c.cancelled_at is null and c.starts_at >= ? and c.starts_at < ?) as fill_rate_week`,
		monthStart, monthStart, monthStart.AddDate(0, -1, 0), monthStart, monthStart,
		weekStart, weekStart.AddDate(0, 0, 7), weekStart, weekStart.AddDate(0, 0, 7))
	if err != nil {
		return s, err
	}

	rule := models.ReminderRule{Kind: models.Inactive, Days: 14}
	inactive, err := actions.Targets(ctx, rule)
	if err != nil {
		return s, err
	}
	s.InactiveMembers = int64(len(inactive))

	today := date.Of(now)
	mrr, err := actions.MRR(ctx, []date.Date{today})
	if err != nil {
		return s, err
	}
	s.MRR = mrr[0].MRR
	departures, err := actions.Departures(ctx, today, 30)
	s.Departures = int64(len(departures))
	return s, err
}
