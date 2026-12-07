package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type CoachTimeEntry struct {
	ID        int64     `json:"id"`
	CoachID   int64     `json:"coach_id"`
	Date      date.Date `json:"date"`
	Minutes   int64     `json:"minutes"`
	Kind      string    `json:"kind" db:",default"`
	Note      string    `json:"note" db:",default"`
	AuthorID  *int64    `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Coach *User `json:"coach,omitzero" model:"belongs_to,foreign_key=coach_id"`
}

func (e CoachTimeEntry) AuditLabel() string { return "Heures du " + e.Date.Format("02/01") }

type Change struct {
	Old any `json:"old"`
	New any `json:"new"`
}

type AuditLog struct {
	ID         int64                       `json:"id"`
	ActorID    *int64                      `json:"actor_id"`
	Action     string                      `json:"action"`
	EntityType string                      `json:"entity_type"`
	EntityID   *int64                      `json:"entity_id"`
	Summary    string                      `json:"summary" db:",default"`
	Changes    *db.JSON[map[string]Change] `json:"changes"`
	CreatedAt  time.Time                   `json:"created_at"`
	UpdatedAt  time.Time                   `json:"updated_at"`

	Actor *User `json:"actor,omitzero" model:"belongs_to,foreign_key=actor_id"`
}
