package offers

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	offers, err := model.Query[models.Offer]().
		WithCountQuery("subscriptions", func(q *model.Builder[models.Subscription]) *model.Builder[models.Subscription] {
			return q.WhereIn("status", []string{"active", "paused", "past_due", "pending"})
		}).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Offers/Index", inertia.Props{"offers": offers,
		"prices": map[string]int64{"dropin": box.DropinPriceCents, "trial": box.TrialPriceCents}})
}

type Form struct {
	Name                 string           `json:"name"`
	Kind                 models.OfferKind `json:"kind"`
	Description          string           `json:"description"`
	PriceCents           int64            `json:"price_cents"`
	RegistrationFeeCents int64            `json:"registration_fee_cents"`
	MaxSessions          *int64           `json:"max_sessions"`
	QuotaPeriod          string           `json:"quota_period"`
	MaxFutureBookings    *int64           `json:"max_future_bookings"`
	ShowWorkout          bool             `json:"show_workout"`
	ShowAttendees        bool             `json:"show_attendees"`
	SessionsCount        *int64           `json:"sessions_count"`
	ValidityDays         *int64           `json:"validity_days"`
	CommitmentMonths     int64            `json:"commitment_months"`
	Active               bool             `json:"active"`
	SoldOnline           bool             `json:"sold_online"`
	Position             int64            `json:"position"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.Membership, models.Pack, models.Trial, models.Dropin)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.PriceCents, rule.Min(0)),
		rule.Field(&f.RegistrationFeeCents, rule.Min(0)),
		rule.Field(&f.MaxSessions, rule.Min(1), rule.Max(62)),
		rule.Field(&f.QuotaPeriod, rule.Required, rule.In("week", "month")),
		rule.Field(&f.MaxFutureBookings, rule.Min(1), rule.Max(60)),
		rule.Field(&f.SessionsCount, rule.Min(1), rule.Max(500)),
		rule.Field(&f.ValidityDays, rule.Min(1), rule.Max(1000)),
		rule.Field(&f.CommitmentMonths, rule.Min(0), rule.Max(36)),
	)
}

// Values are the columns the form sets.
func (f Form) Values() db.Values {
	return db.Values{"name": f.Name, "kind": f.Kind, "description": f.Description, "price_cents": f.PriceCents,
		"registration_fee_cents": f.RegistrationFeeCents, "max_sessions": f.MaxSessions,
		"quota_period": f.QuotaPeriod, "max_future_bookings": f.MaxFutureBookings, "show_workout": f.ShowWorkout, "show_attendees": f.ShowAttendees, "sessions_count": f.SessionsCount,
		"validity_days": f.ValidityDays, "commitment_months": f.CommitmentMonths, "active": f.Active, "sold_online": f.SoldOnline, "position": f.Position}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	o := form.Offer()
	return support.Outcome(r, model.Create(r, &o), "Formule créée")
}

func Update(r *web.Request) *web.Response {
	o, err := model.FromRoute[models.Offer](r, "offer")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	// The kind decides who bills the month and how the accounts read past payments...
	if form.Kind != o.Kind {
		held, err := model.Query[models.Subscription]().WhereEq("offer_id", o.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if held {
			return support.Refuse(r, "Des adhérents ont eu cette formule : son type ne peut plus changer. Crée une nouvelle formule.")
		}
	}
	return support.Outcome(r, model.Update(r, &o, form.Values()), "Formule corrigée pour tous : ses abonnés gardent leur tarif mais suivent ses nouvelles règles")
}

// Offer is a new formula made of the form.
func (f Form) Offer() models.Offer {
	return models.Offer{Name: f.Name, Kind: f.Kind, Description: f.Description, PriceCents: f.PriceCents,
		RegistrationFeeCents: f.RegistrationFeeCents, MaxSessions: f.MaxSessions, QuotaPeriod: f.QuotaPeriod,
		MaxFutureBookings: f.MaxFutureBookings, ShowWorkout: f.ShowWorkout, ShowAttendees: f.ShowAttendees, SessionsCount: f.SessionsCount,
		ValidityDays: f.ValidityDays, CommitmentMonths: f.CommitmentMonths, Active: f.Active, SoldOnline: f.SoldOnline, Position: f.Position}
}
