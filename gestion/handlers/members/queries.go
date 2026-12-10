package members

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type Filters struct {
	Q       string `json:"q"`
	Status  string `json:"statut"`
	OfferID int64  `json:"formule"`
	Page    int    `json:"page"`
	Format  string `json:"format"`
}

type Row struct {
	ID        int64      `json:"id" db:"id"`
	FirstName string     `json:"first_name" db:"first_name"`
	LastName  string     `json:"last_name" db:"last_name"`
	Email     string     `json:"email" db:"email"`
	Phone     string     `json:"phone" db:"phone"`
	Status    string     `json:"status" db:"status"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	OfferName *string    `json:"offer_name" db:"offer_name"`
	SubStatus *string    `json:"sub_status" db:"sub_status"`
	EndDate   *date.Date `json:"end_date" db:"end_date"`
	LastVisit *time.Time `json:"last_visit" db:"last_visit"`
	Visits30  int64      `json:"visits_30" db:"visits_30"`
	CertUntil *date.Date `json:"medical_certificate_until" db:"medical_certificate_until"`
	HasIBAN   bool       `json:"has_iban" db:"has_iban"`
}

type Page struct {
	Data        []Row `json:"data"`
	CurrentPage int   `json:"current_page"`
	LastPage    int   `json:"last_page"`
	Total       int64 `json:"total"`
	PerPage     int   `json:"per_page"`
	From        int   `json:"from"`
	To          int   `json:"to"`
}

const perPage = 30

const rowSelect = `select u.id, u.first_name, u.last_name, u.email, u.phone, u.status, u.created_at,
	s.offer_name, s.status as sub_status, s.end_date, u.medical_certificate_until, u.iban_last4 <> '' as has_iban,
	v.last_visit, coalesce(v.visits_30, 0) as visits_30
	from users u
	left join lateral (
		select o.name as offer_name, s.status, s.end_date from subscriptions s join offers o on o.id = s.offer_id
		where s.user_id = u.id
		order by (s.status in ('active','past_due','paused','pending')) desc, s.start_date desc limit 1
	) s on true
	left join lateral (
		select max(c.starts_at) as last_visit,
			count(*) filter (where c.starts_at >= now() - interval '30 days') as visits_30
		from bookings b join classes c on c.id = b.class_id
		where b.user_id = u.id and b.status = 'booked' and c.starts_at < now() and coalesce(b.attendance, 'present') = 'present'
	) v on true
	where u.role = 'member'`

func where(f Filters) (string, []any) {
	var sql strings.Builder
	var args []any
	if q := strings.TrimSpace(f.Q); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sql.WriteString(` and (lower(u.first_name || ' ' || u.last_name) like ? or lower(u.email) like ? or replace(u.phone, ' ', '') like ?)`)
		args = append(args, like, like, "%"+strings.ReplaceAll(q, " ", "")+"%")
	}
	switch f.Status {
	case "actifs":
		sql.WriteString(` and u.status = 'active' and s.status in ('active','paused','past_due','pending')`)
	case "impayes":
		sql.WriteString(` and s.status = 'past_due'`)
	case "sans":
		sql.WriteString(` and u.status = 'active' and (s.status is null or s.status in ('cancelled','expired'))`)
	case "inactifs":
		sql.WriteString(` and u.status = 'active' and s.status = 'active' and (v.last_visit is null or v.last_visit < now() - interval '14 days')`)
	case "archives":
		sql.WriteString(` and u.status = 'archived'`)
	default:
		sql.WriteString(` and u.status = 'active'`)
	}
	if f.OfferID > 0 {
		sql.WriteString(` and exists (select 1 from subscriptions x where x.user_id = u.id and x.offer_id = ? and x.status in ('active','paused','past_due'))`)
		args = append(args, f.OfferID)
	}
	return sql.String(), args
}

func list(ctx context.Context, f Filters) (Page, error) {
	filter, args := where(f)
	var total struct {
		Count int64 `json:"count"`
	}
	if err := db.SelectOneInto(ctx, &total, `select count(*) as count from (`+rowSelect+filter+`) t`, args...); err != nil {
		return Page{}, err
	}
	page := max(f.Page, 1)
	rows, err := db.Select[Row](ctx, rowSelect+filter+` order by u.last_name, u.first_name limit ? offset ?`,
		append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		return Page{}, err
	}
	last := max(1, int((total.Count+perPage-1)/perPage))
	from := (page-1)*perPage + 1
	return Page{Data: rows, CurrentPage: page, LastPage: last, Total: total.Count, PerPage: perPage,
		From: from, To: from + len(rows) - 1}, nil
}

func search(ctx context.Context, q string) ([]Row, error) {
	filter, args := where(Filters{Q: q})
	return db.Select[Row](ctx, rowSelect+filter+` order by u.last_name, u.first_name limit 12`, args...)
}

func statusCounts(ctx context.Context) (map[string]int64, error) {
	counts := map[string]int64{}
	for _, status := range []string{"actifs", "inactifs", "impayes", "sans", "archives"} {
		filter, args := where(Filters{Status: status})
		var n struct {
			Count int64 `json:"count"`
		}
		if err := db.SelectOneInto(ctx, &n, `select count(*) as count from (`+rowSelect+filter+`) t`, args...); err != nil {
			return nil, err
		}
		counts[status] = n.Count
	}
	return counts, nil
}

type Stats struct {
	Visits      int64      `json:"visits"`
	Visits30    int64      `json:"visits_30" db:"visits_30"`
	NoShows     int64      `json:"no_shows"`
	LateCancels int64      `json:"late_cancels"`
	LastVisit   *time.Time `json:"last_visit"`
	Spent       int64      `json:"spent"`
	Due         int64      `json:"due"`
}

// loadProfile gives coaches the member's file without the money and the box's history, which only
// the managers see.
func loadProfile(ctx context.Context, member models.User, manager bool) (inertia.Props, error) {
	subs, err := model.Query[models.Subscription]().With("offer").WhereEq("user_id", member.ID).Latest("start_date").Get(ctx)
	if err != nil {
		return nil, err
	}
	payments := []models.Payment{}
	if manager {
		if payments, err = model.Query[models.Payment]().With("invoices").WhereEq("user_id", member.ID).Latest("created_at").Limit(60).Get(ctx); err != nil {
			return nil, err
		}
	}
	bookings, err := model.Query[models.Booking]().With("class.class_type").WhereEq("user_id", member.ID).
		OrderByRaw("(select starts_at from classes where classes.id = bookings.class_id) desc").Limit(40).Get(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := model.Query[models.SentEmail]().WhereEq("user_id", member.ID).Latest("id").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	history := []models.AuditLog{}
	if manager {
		history, err = model.Query[models.AuditLog]().With("actor").WhereRaw(
			`(entity_type = 'user' and entity_id = ?) or (entity_type = 'subscription' and entity_id in (select id from subscriptions where user_id = ?))
			or (entity_type = 'booking' and entity_id in (select id from bookings where user_id = ?))
			or (entity_type = 'payment' and entity_id in (select id from payments where user_id = ?))
			or (entity_type = 'no_show' and entity_id in (select id from no_shows where user_id = ?))
			or (entity_type = 'member_note' and entity_id in (select id from member_notes where member_id = ?))`,
			member.ID, member.ID, member.ID, member.ID, member.ID, member.ID).Latest("id").Limit(40).Get(ctx)
		if err != nil {
			return nil, err
		}
	}
	purchases, err := model.Query[models.Sale]().With("items", "payment").WhereEq("user_id", member.ID).Latest("id").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	// Former formulas stay available to the desk, to give a member a special price...
	offers, err := model.Query[models.Offer]().OrderByDesc("active").OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	var stats Stats
	err = db.SelectOneInto(ctx, &stats, `select
		count(*) filter (where b.status = 'booked' and c.starts_at < now() and coalesce(b.attendance,'present') = 'present') as visits,
		count(*) filter (where b.status = 'booked' and c.starts_at < now() and c.starts_at >= now() - interval '30 days' and coalesce(b.attendance,'present') = 'present') as visits_30,
		count(*) filter (where b.attendance = 'absent') as no_shows,
		count(*) filter (where b.status = 'late_cancel') as late_cancels,
		max(c.starts_at) filter (where b.status = 'booked' and c.starts_at < now()) as last_visit,
		(select coalesce(sum(amount_cents),0) from payments where user_id = ? and status = 'paid') as spent,
		(select coalesce(sum(amount_cents),0) from payments where user_id = ? and status in ('pending','failed')) as due
		from bookings b join classes c on c.id = b.class_id where b.user_id = ?`, member.ID, member.ID, member.ID)
	if err != nil {
		return nil, err
	}
	if !manager {
		stats.Spent, stats.Due = 0, 0
		member, subs, purchases, emails = forCoaches(member, subs, purchases, emails)
	}
	performances, err := actions.PerformanceHistory(ctx, member.ID)
	if err != nil {
		return nil, err
	}
	exercises, err := model.Query[models.Exercise]().WhereEq("archived", false).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	return inertia.Props{
		"member": member, "subscriptions": subs, "payments": payments, "bookings": bookings,
		"emails": emails, "history": history, "offers": offers, "stats": stats, "purchases": purchases,
		"performances": performances, "exercises": exercises,
	}, nil
}

// forCoaches leaves out of a member's file what only the managers handle: bank details, prices and
// the payment provider's references, sales' payments, and the emails' text, which may carry payment
// links...
func forCoaches(member models.User, subs []models.Subscription, purchases []models.Sale, emails []models.SentEmail) (models.User, []models.Subscription, []models.Sale, []models.SentEmail) {
	member.IBANLast4, member.BIC, member.IBANHolder, member.SepaMandateAt = "", "", "", nil
	member.PaymentProvider, member.PaymentCustomerRef, member.HourlyRateCents = "", "", 0
	for i := range subs {
		s := &subs[i]
		s.PriceCents, s.RegistrationFee, s.DiscountCents, s.PromoCodeID = 0, 0, 0, nil
		s.PaymentProvider, s.ProviderSubRef, s.CheckoutURL = "", "", ""
	}
	for i := range purchases {
		purchases[i].Payment = nil
	}
	for i := range emails {
		emails[i].Body = ""
	}
	return member, subs, purchases, emails
}
