package models

import "time"

type FeedPost struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Body          string    `json:"body" db:",default"`
	Pinned        bool      `json:"pinned" db:",default"`
	Published     bool      `json:"published" db:",default"`
	NotifyMembers bool      `json:"notify_members" db:",default"`
	AuthorID      *int64    `json:"author_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Author *User `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}

func (p FeedPost) AuditLabel() string { return p.Title }

type EmailTemplate struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Enabled   bool      `json:"enabled" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t EmailTemplate) AuditLabel() string { return "Modèle d'e-mail « " + t.Key + " »" }

type SentEmail struct {
	ID          int64      `json:"id"`
	UserID      *int64     `json:"user_id"`
	ToEmail     string     `json:"to_email"`
	TemplateKey string     `json:"template_key" db:",default"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	Status      string     `json:"status" db:",default"`
	Error       string     `json:"error" db:",default"`
	SentAt      *time.Time `json:"sent_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ReminderKind string

const (
	Inactive       ReminderKind = "inactive"
	FrequencyDrop  ReminderKind = "frequency_drop"
	Expiring       ReminderKind = "expiring"
	TrialFollowup  ReminderKind = "trial_followup"
	BirthdayGreets ReminderKind = "birthday"
)

type ReminderRule struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	Kind         ReminderKind `json:"kind"`
	Days         int64        `json:"days" db:",default"`
	DropPercent  int64        `json:"drop_percent" db:",default"`
	CooldownDays int64        `json:"cooldown_days" db:",default"`
	TemplateKey  string       `json:"template_key"`
	Active       bool         `json:"active" db:",default"`
	LastRunAt    *time.Time   `json:"last_run_at"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

func (r ReminderRule) AuditLabel() string { return r.Name }

type ReminderLog struct {
	ID             int64     `json:"id"`
	ReminderRuleID int64     `json:"reminder_rule_id"`
	UserID         int64     `json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
