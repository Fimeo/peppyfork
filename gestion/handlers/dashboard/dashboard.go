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
	"app/features"
	"app/models"
	"app/tenancy"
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
	on, err := features.Of(r)
	if err != nil {
		return web.Fail(err)
	}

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

	alerts := map[int64][]Alert{}
	if on[features.MemberNotes.Name()] {
		if alerts, err = classAlerts(r, today, user); err != nil {
			return web.Fail(err)
		}
	}
	tasks := []models.Task{}
	if on[features.Tasks.Name()] {
		tasks, err = model.Query[models.Task]().With("member").Scope(models.OpenTasksOf(user)).
			OrderByRaw("due_on asc nulls last, id").Limit(3).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for i := range tasks {
			tasks[i].Member = tasks[i].Member.Card()
		}
	}
	props := inertia.Props{"today": today, "now": now, "alerts": alerts, "tasks": tasks}

	if !user.IsAdmin() {
		if !on[features.TimeTracking.Name()] {
			return inertia.Render("Dashboard", props)
		}
		monthStart := date.FirstOfMonth(dayStart)
		hours, err := actions.HoursReport(r, monthStart, monthStart.AddDate(0, 1, 0), user.ID)
		if err != nil {
			return web.Fail(err)
		}
		props["hours"] = hours
		return inertia.Render("Dashboard", props)
	}

	stats, err := cache.Remember(r, tenancy.Key(r, "dashboard:stats"), time.Minute, func(ctx context.Context) (Stats, error) {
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
	failed, err := model.Query[models.Payment]().With("user").WhereEq("status", "failed").
		OrderByRaw("failed_at desc nulls last, id desc").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range failed {
		failed[i].User = failed[i].User.Card()
	}
	followUps, err := model.Query[models.Prospect]().WhereIn("status", models.OpenProspectStatuses).
		WhereLe("next_follow_up", date.Of(now)).OrderBy("next_follow_up").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props["failed"] = failed
	if on[features.Prospects.Name()] {
		props["followUps"] = followUps
	}
	props["stats"] = stats
	props["expiring"] = expiring
	if on[features.Shop.Name()] {
		props["lowStock"] = lowStock
	}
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

// Alert is a pinned note about someone booked on one of today's classes, for the coach to see...
type Alert struct {
	Name string `json:"name"`
	Body string `json:"body"`
}

func classAlerts(ctx context.Context, classes []models.Class, me *models.User) (map[int64][]Alert, error) {
	alerts := map[int64][]Alert{}
	ids := []int64{0}
	for _, c := range classes {
		ids = append(ids, c.ID)
	}
	bookings, err := model.Query[models.Booking]().With("user").WhereIn("class_id", ids).
		WhereEq("status", models.Booked).WhereNotNull("user_id").Get(ctx)
	if err != nil || len(bookings) == 0 {
		return alerts, err
	}
	members := []int64{0}
	for _, b := range bookings {
		members = append(members, *b.UserID)
	}
	notes, err := model.Query[models.MemberNote]().Scope(models.NotesVisibleTo(me)).
		WhereEq("pinned", true).WhereIn("member_id", members).OrderByDesc("created_at").Get(ctx)
	if err != nil {
		return alerts, err
	}
	for _, b := range bookings {
		for _, n := range notes {
			if n.MemberID == *b.UserID && b.User != nil {
				alerts[b.ClassID] = append(alerts[b.ClassID], Alert{Name: shortName(*b.User), Body: n.Body})
			}
		}
	}
	return alerts, nil
}

func shortName(u models.User) string {
	if initial := []rune(u.LastName); len(initial) > 0 {
		return u.FirstName + " " + string(initial[0]) + "."
	}
	return u.FirstName
}
