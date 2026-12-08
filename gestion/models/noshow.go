package models

import "time"

const (
	NoShowByStaff   = "staff"   // marked absent by the team
	NoShowByCheckin = "checkin" // not checked in when the class ended
)

// NoShow is a member who booked a class and did not come, with what it cost them: the session
// used, a fee to collect, bookings suspended. A waived one costs nothing anymore...
type NoShow struct {
	ID          int64      `json:"id"`
	BookingID   int64      `json:"booking_id"`
	UserID      int64      `json:"user_id"`
	ClassID     int64      `json:"class_id"`
	OccurredAt  time.Time  `json:"occurred_at"`
	Source      string     `json:"source"`
	SessionUsed bool       `json:"session_used"`
	PaymentID   *int64     `json:"payment_id"`
	BannedUntil *time.Time `json:"banned_until"`
	WaivedAt    *time.Time `json:"waived_at"`
	WaivedByID  *int64     `json:"waived_by_id"`
	WaiveReason string     `json:"waive_reason" db:",default"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Class    *Class   `json:"class,omitzero" model:"belongs_to"`
	User     *User    `json:"user,omitzero" model:"belongs_to"`
	Payment  *Payment `json:"payment,omitzero" model:"belongs_to"`
	WaivedBy *User    `json:"waived_by,omitzero" model:"belongs_to,foreign_key=waived_by_id"`
}

func (NoShow) TableName() string { return "no_shows" }

func (n NoShow) AuditLabel() string {
	if n.User != nil {
		return "Absence de " + n.User.Name()
	}
	return "Absence à un cours"
}

func (n NoShow) Waived() bool { return n.WaivedAt != nil }
