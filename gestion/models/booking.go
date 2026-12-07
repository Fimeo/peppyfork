package models

import "time"

type BookingStatus string

const (
	Booked     BookingStatus = "booked"
	Waitlisted BookingStatus = "waitlist"
	Cancelled  BookingStatus = "cancelled"
	LateCancel BookingStatus = "late_cancel"
)

type Booking struct {
	ID               int64         `json:"id"`
	ClassID          int64         `json:"class_id"`
	UserID           *int64        `json:"user_id"`
	SubscriptionID   *int64        `json:"subscription_id"`
	Kind             string        `json:"kind" db:",default"`
	GuestName        string        `json:"guest_name" db:",default"`
	GuestEmail       string        `json:"guest_email" db:",default"`
	GuestPhone       string        `json:"guest_phone" db:",default"`
	Status           BookingStatus `json:"status" db:",default"`
	WaitlistPosition *int64        `json:"waitlist_position"`
	Attendance       *string       `json:"attendance"`
	Forced           bool          `json:"forced" db:",default"`
	PriceCents       int64         `json:"price_cents" db:",default"`
	Paid             bool          `json:"paid" db:",default"`
	CreatedBy        *int64        `json:"created_by"`
	CancelledAt      *time.Time    `json:"cancelled_at"`
	CheckedInAt      *time.Time    `json:"checked_in_at"`
	CheckinMethod    *string       `json:"checkin_method"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`

	Class        *Class        `json:"class,omitzero" model:"belongs_to"`
	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Subscription *Subscription `json:"subscription,omitzero" model:"belongs_to"`
}

func (b Booking) AuditLabel() string {
	who := b.GuestName
	if b.User != nil {
		who = b.User.Name()
	}
	if who == "" {
		return "Réservation"
	}
	return "Réservation de " + who
}

func (b Booking) IsActive() bool { return b.Status == Booked || b.Status == Waitlisted }
