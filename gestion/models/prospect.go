package models

import (
	"time"

	"go.laravel.com/date"
)

type ProspectStatus string

const (
	ProspectNew         ProspectStatus = "new"
	ProspectContacted   ProspectStatus = "contacted"
	ProspectTrialBooked ProspectStatus = "trial_booked"
	ProspectTrialDone   ProspectStatus = "trial_done"
	ProspectConverted   ProspectStatus = "converted"
	ProspectLost        ProspectStatus = "lost"
)

// ProspectStatuses are the pipeline's steps, in order.
var ProspectStatuses = []ProspectStatus{ProspectNew, ProspectContacted, ProspectTrialBooked, ProspectTrialDone, ProspectConverted, ProspectLost}

// OpenProspectStatuses are the steps where the team still follows the person up.
var OpenProspectStatuses = []ProspectStatus{ProspectNew, ProspectContacted, ProspectTrialBooked, ProspectTrialDone}

// Where a prospect heard of the box or reached it.
const (
	SourceForm     = "form"
	SourceDesk     = "desk"
	SourceSocial   = "social"
	SourceReferral = "referral"
	SourceOther    = "other"
)

var ProspectSources = []string{SourceForm, SourceDesk, SourceSocial, SourceReferral, SourceOther}

// ProspectLevels are what the person says of their sport so far.
var ProspectLevels = map[string]string{
	"beginner": "Débutant(e), peu de sport",
	"active":   "Sportif(ve) régulier(ère)",
	"crossfit": "J'ai déjà fait du CrossFit",
}

type Prospect struct {
	ID           int64          `json:"id"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name" db:",default"`
	Email        string         `json:"email" db:",default"`
	Phone        string         `json:"phone" db:",default"`
	Level        string         `json:"level" db:",default"`
	Goal         string         `json:"goal" db:",default"`
	Source       string         `json:"source" db:",default"`
	Status       ProspectStatus `json:"status" db:",default"`
	LostReason   string         `json:"lost_reason" db:",default"`
	Notes        string         `json:"notes" db:",default"`
	NextFollowUp *date.Date     `json:"next_follow_up"`
	AssignedToID *int64         `json:"assigned_to_id"`
	UserID       *int64         `json:"user_id"`
	BookingID    *int64         `json:"booking_id"`
	ConsentAt    *time.Time     `json:"consent_at"`
	ConvertedAt  *time.Time     `json:"converted_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	AssignedTo *User    `json:"assigned_to,omitzero" model:"belongs_to,foreign_key=assigned_to_id"`
	Booking    *Booking `json:"booking,omitzero" model:"belongs_to"`
}

func (p Prospect) Name() string { return User{FirstName: p.FirstName, LastName: p.LastName}.Name() }

func (p Prospect) AuditLabel() string { return "Prospect " + p.Name() }

func (p Prospect) IsOpen() bool {
	for _, s := range OpenProspectStatuses {
		if p.Status == s {
			return true
		}
	}
	return false
}
