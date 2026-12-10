// Package subscriptions shows members their formulas through the API, current ones first.
package subscriptions

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Offer struct {
	ID                int64            `json:"id"`
	Name              string           `json:"name"`
	Kind              models.OfferKind `json:"kind"`
	Description       string           `json:"description"`
	PriceCents        int64            `json:"price_cents"`
	MaxSessions       *int64           `json:"max_sessions"`
	QuotaPeriod       string           `json:"quota_period"`
	MaxFutureBookings *int64           `json:"max_future_bookings"`
	SessionsCount     *int64           `json:"sessions_count"`
	ValidityDays      *int64           `json:"validity_days"`
	CommitmentMonths  int64            `json:"commitment_months"`
	ShowWorkout       bool             `json:"show_workout"`
	ShowAttendees     bool             `json:"show_attendees"`
}

type Subscription struct {
	ID              int64                     `json:"id"`
	Status          models.SubscriptionStatus `json:"status"`
	StartDate       date.Date                 `json:"start_date"`
	EndDate         *date.Date                `json:"end_date"`
	CommitmentUntil *date.Date                `json:"commitment_until"`
	SessionsLeft    *int64                    `json:"sessions_left"`
	PriceCents      int64                     `json:"price_cents"`
	PaymentMethod   string                    `json:"payment_method"`
	PausedFrom      *date.Date                `json:"paused_from"`
	PausedUntil     *date.Date                `json:"paused_until"`
	Offer           *Offer                    `json:"offer"`
}

func Index(r *web.Request) *web.Response {
	found, err := model.Query[models.Subscription]().With("offer").WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByRaw("case when status in ('active','past_due','paused','pending') then 0 else 1 end").
		OrderByDesc("start_date").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]Subscription, len(found))
	for i, s := range found {
		list[i] = Of(s)
	}
	return web.JSON(map[string]any{"data": list})
}

// Of is a formula as the member reads it: never the team's notes, discounts or payment references.
func Of(s models.Subscription) Subscription {
	sub := Subscription{ID: s.ID, Status: s.Status, StartDate: s.StartDate, EndDate: s.EndDate,
		CommitmentUntil: s.CommitmentUntil, SessionsLeft: s.SessionsLeft, PriceCents: s.PriceCents,
		PaymentMethod: s.PaymentMethod, PausedFrom: s.PausedFrom, PausedUntil: s.PausedUntil}
	if o := s.Offer; o != nil {
		sub.Offer = &Offer{ID: o.ID, Name: o.Name, Kind: o.Kind, Description: o.Description, PriceCents: o.PriceCents,
			MaxSessions: o.MaxSessions, QuotaPeriod: o.QuotaPeriod, MaxFutureBookings: o.MaxFutureBookings,
			SessionsCount: o.SessionsCount, ValidityDays: o.ValidityDays, CommitmentMonths: o.CommitmentMonths,
			ShowWorkout: o.ShowWorkout, ShowAttendees: o.ShowAttendees}
	}
	return sub
}
