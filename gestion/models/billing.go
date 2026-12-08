package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type OfferKind string

const (
	Membership OfferKind = "membership"
	Pack       OfferKind = "pack"
	Trial      OfferKind = "trial"
	Dropin     OfferKind = "dropin"
)

type Offer struct {
	ID                   int64     `json:"id"`
	Name                 string    `json:"name"`
	Kind                 OfferKind `json:"kind"`
	Description          string    `json:"description" db:",default"`
	PriceCents           int64     `json:"price_cents" db:",default"`
	RegistrationFeeCents int64     `json:"registration_fee_cents" db:",default"`
	MaxSessions          *int64    `json:"max_sessions"`
	QuotaPeriod          string    `json:"quota_period" db:",default"`
	MaxFutureBookings    *int64    `json:"max_future_bookings"`
	ShowWorkout          bool      `json:"show_workout"`
	ShowAttendees        bool      `json:"show_attendees"`
	SessionsCount        *int64    `json:"sessions_count"`
	ValidityDays         *int64    `json:"validity_days"`
	CommitmentMonths     int64     `json:"commitment_months" db:",default"`
	Active               bool      `json:"active"`
	SoldOnline           bool      `json:"sold_online" db:",default"`
	Position             int64     `json:"position" db:",default"`
	ReplacedByID         *int64    `json:"replaced_by_id"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`

	Subscriptions      []Subscription `json:"subscriptions,omitzero" model:"has_many"`
	SubscriptionsCount *int           `json:"subscriptions_count,omitzero" model:"count"`
}

func (o Offer) AuditLabel() string { return o.Name }

func (o Offer) IsRecurring() bool { return o.Kind == Membership }

// QuotaWindow is the week or month around at (in the box's time zone) that the offer's session
// quota counts over...
func (o Offer) QuotaWindow(at time.Time) (from, until time.Time) {
	if o.QuotaPeriod == "month" {
		from = date.FirstOfMonth(at)
		return from, from.AddDate(0, 1, 0)
	}
	from = date.StartOfWeek(at)
	return from, from.AddDate(0, 0, 7)
}

type SubscriptionStatus string

const (
	Pending SubscriptionStatus = "pending"
	Active  SubscriptionStatus = "active"
	Paused  SubscriptionStatus = "paused"
	PastDue SubscriptionStatus = "past_due"
	Ended   SubscriptionStatus = "cancelled"
	Expired SubscriptionStatus = "expired"
)

// A monthly membership is due on the day it started, or on the 1st of each month after a first
// month paid pro rata.
const (
	AnchorAnniversary  = "anniversary"
	AnchorFirstOfMonth = "first_of_month"
)

type Subscription struct {
	ID              int64              `json:"id"`
	UserID          int64              `json:"user_id"`
	OfferID         int64              `json:"offer_id"`
	Status          SubscriptionStatus `json:"status" db:",default"`
	StartDate       date.Date          `json:"start_date"`
	EndDate         *date.Date         `json:"end_date"`
	CommitmentUntil *date.Date         `json:"commitment_until"`
	SessionsLeft    *int64             `json:"sessions_left"`
	PriceCents      int64              `json:"price_cents"`
	RegistrationFee int64              `json:"registration_fee_cents" db:"registration_fee_cents,default"`
	PaymentMethod   string             `json:"payment_method" db:",default"`
	PaymentProvider string             `json:"payment_provider" db:",default"`
	BillingAnchor   string             `json:"billing_anchor" db:",default"`
	ProviderSubRef  string             `json:"provider_subscription_ref" db:"provider_subscription_ref,default"`
	CheckoutURL     string             `json:"checkout_url" db:"checkout_url,default"`
	PausedFrom      *date.Date         `json:"paused_from"`
	PausedUntil     *date.Date         `json:"paused_until"`
	Notes           string             `json:"notes" db:",default"`
	PromoCodeID     *int64             `json:"promo_code_id"`
	DiscountCents   int64              `json:"discount_cents" db:",default"`
	CancelledAt     *time.Time         `json:"cancelled_at"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Offer     *Offer     `json:"offer,omitzero" model:"belongs_to"`
	PromoCode *PromoCode `json:"promo_code,omitzero" model:"belongs_to"`
}

func (s Subscription) AuditLabel() string {
	label := "Abonnement"
	if s.Offer != nil {
		label = s.Offer.Name
	}
	if s.User != nil {
		label += " de " + s.User.Name()
	}
	return label
}

// CoversDay reports whether the subscription lets its member book a class on day...
func (s Subscription) CoversDay(day date.Date) bool {
	if s.Status != Active && s.Status != PastDue {
		return false
	}
	if day.Before(s.StartDate) || (s.EndDate != nil && day.After(*s.EndDate)) {
		return false
	}
	if s.PausedFrom != nil && s.PausedUntil != nil && !day.Before(*s.PausedFrom) && !day.After(*s.PausedUntil) {
		return false
	}
	return s.SessionsLeft == nil || *s.SessionsLeft > 0
}

// PayOnline is the payment method of the formulas the member pays on the payment provider's page,
// then billed by the provider every month...
const PayOnline = "online"

type Payment struct {
	ID             int64  `json:"id"`
	UserID         *int64 `json:"user_id"`
	SubscriptionID *int64 `json:"subscription_id"`
	SaleID         *int64 `json:"sale_id"`
	BookingID      *int64 `json:"booking_id"`
	// ClassID and BookingKind are a class bought online, booked once the payment comes in.
	ClassID       *int64     `json:"class_id"`
	BookingKind   string     `json:"booking_kind" db:",default"`
	Label         string     `json:"label" db:",default"`
	AmountCents   int64      `json:"amount_cents"`
	Status        string     `json:"status" db:",default"`
	Method        string     `json:"method" db:",default"`
	Provider      string     `json:"provider" db:",default"`
	ProviderRef   string     `json:"provider_ref" db:",default"`
	DueDate       *date.Date `json:"due_date"`
	PaidAt        *time.Time `json:"paid_at"`
	FailureReason string     `json:"failure_reason" db:",default"`
	FailedAt      *time.Time `json:"failed_at"`
	DunningStage  int64      `json:"dunning_stage" db:",default"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Subscription *Subscription `json:"subscription,omitzero" model:"belongs_to"`
	Sale         *Sale         `json:"sale,omitzero" model:"belongs_to"`
	Invoices     []Invoice     `json:"invoices,omitzero" model:"has_many"`
}

func (p Payment) AuditLabel() string { return "Paiement " + p.Label }

// Creating and Updating date a refusal, which the follow-up of refused payments counts from, and
// start that follow-up over each time the payment is refused again...
func (p *Payment) Creating(ctx context.Context) error {
	if p.Status == "failed" && p.FailedAt == nil {
		p.FailedAt = new(date.Now(ctx))
	}
	return nil
}

func (p *Payment) Updating(ctx context.Context, values db.Values) error {
	status, ok := values["status"].(string)
	if !ok || status == p.Status {
		return nil
	}
	if status == "failed" {
		values["failed_at"] = date.Now(ctx)
	}
	values["dunning_stage"] = 0
	return nil
}
