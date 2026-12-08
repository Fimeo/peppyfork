package payments

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Status string `json:"statut"`
	Month  string `json:"mois"`
	Method string `json:"methode"`
	Q      string `json:"q"`
}

func (f Filters) Query(r *web.Request) *model.Builder[models.Payment] {
	q := model.Query[models.Payment]()
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Method != "" {
		q = q.WhereEq("method", f.Method)
	}
	if start, ok := monthStart(f.Month); ok {
		q = q.WhereRaw("coalesce(paid_at, due_date::timestamptz, created_at) >= ? and coalesce(paid_at, due_date::timestamptz, created_at) < ?",
			start, start.AddDate(0, 1, 0))
	}
	if f.Q != "" {
		like := "%" + f.Q + "%"
		q = q.WhereRaw(`(label ilike ? or user_id in (select id from users where first_name || ' ' || last_name ilike ? or email ilike ?)
			or sale_id in (select id from sales where customer_name ilike ?))`, like, like, like, like)
	}
	return q
}

func monthStart(month string) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01", month, support.Paris())
	return t, err == nil
}

type Totals struct {
	Paid     int64 `json:"paid"`
	Pending  int64 `json:"pending"`
	Failed   int64 `json:"failed"`
	Refunded int64 `json:"refunded"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := filters.Query(r).With("user", "invoices").OrderByRaw("coalesce(paid_at, due_date::timestamptz, created_at) desc, id desc").Paginate(r, r.Page(40))
	if err != nil {
		return web.Fail(err)
	}
	var totals Totals
	month := filters
	month.Status = ""
	sums, err := month.Query(r).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, p := range sums {
		switch p.Status {
		case "paid":
			totals.Paid += p.AmountCents
		case "pending":
			totals.Pending += p.AmountCents
		case "failed":
			totals.Failed += p.AmountCents
		case "refunded":
			totals.Refunded += p.AmountCents
		}
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	dunning := inertia.Props{"steps": box.DunningSteps.V, "suspend_days": box.DunningSuspendDays}
	return inertia.Render("Payments/Index", inertia.Props{"payments": page, "filters": filters, "totals": totals, "dunning": dunning})
}

type Form struct {
	UserID      *int64     `json:"user_id"`
	Label       string     `json:"label"`
	AmountCents int64      `json:"amount_cents"`
	Method      string     `json:"method"`
	Status      string     `json:"status"`
	DueDate     *date.Date `json:"due_date"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Exists("users", "id")),
		rule.Field(&f.Label, rule.Required, rule.Max(150)),
		rule.Field(&f.AmountCents, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("sepa", "online", "card", "cash", "transfer", "check")),
		rule.Field(&f.Status, rule.Required, rule.In("paid", "pending")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.Payment{UserID: form.UserID, Label: form.Label, AmountCents: form.AmountCents, Method: form.Method,
		Status: form.Status, DueDate: form.DueDate}
	if form.Status == "paid" {
		p.PaidAt = new(date.Now(r))
	}
	return support.Outcome(r, model.Create(r, &p), "Paiement enregistré")
}

type Change struct {
	Status string `json:"status"`
	Method string `json:"method"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("paid", "pending", "cancelled", "refunded")),
		rule.Field(&f.Method, rule.In("sepa", "online", "card", "cash", "transfer", "check")),
	)
}

func Update(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	// A debit asked to the provider settles through its notification, not by hand...
	if p.Status == "pending" && p.ProviderRef != "" && form.Status != "pending" {
		return support.Refuse(r, "Un prélèvement est en cours pour ce paiement : son résultat arrivera du prestataire de paiement")
	}
	values := db.Values{"status": form.Status}
	// A refused debit put back in waiting is debited again by the next daily run...
	if form.Status == "pending" && p.Status == "failed" && p.Method == "sepa" {
		values["provider_ref"] = ""
		values["failure_reason"] = ""
	}
	if form.Method != "" {
		values["method"] = form.Method
	}
	if form.Status == "paid" {
		values["paid_at"] = date.Now(r)
		values["failure_reason"] = ""
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &p, values); err != nil {
			return err
		}
		if form.Status == "paid" {
			return actions.RestoreGoodStanding(ctx, p.SubscriptionID)
		}
		return nil
	})
	labels := map[string]string{"paid": "Paiement encaissé", "pending": "Paiement remis en attente", "cancelled": "Paiement annulé", "refunded": "Paiement remboursé"}
	return support.Outcome(r, err, labels[form.Status])
}
