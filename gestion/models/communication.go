package models

import (
	"time"

	"go.laravel.com/model"
)

// FeedAudience is who a feed post is for: who reads it in the member space and who gets it by
// email. Staff always see every post in the back office.
type FeedAudience string

const (
	AudienceActive FeedAudience = "active" // a subscription running: active or past due
	AudienceClass  FeedAudience = "class"  // booked on one class
	AudienceAll    FeedAudience = "all"    // every member account, current and former
	AudienceFormer FeedAudience = "former" // had a subscription, none running, paused or starting
)

type FeedPost struct {
	ID            int64        `json:"id"`
	Title         string       `json:"title"`
	Body          string       `json:"body" db:",default"`
	Pinned        bool         `json:"pinned" db:",default"`
	Published     bool         `json:"published"`
	NotifyMembers bool         `json:"notify_members" db:",default"`
	AuthorID      *int64       `json:"author_id"`
	Audience      FeedAudience `json:"audience" db:",default"`
	ClassID       *int64       `json:"class_id"`
	NotifiedAt    *time.Time   `json:"notified_at"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`

	Author *User  `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
	Class  *Class `json:"class,omitzero" model:"belongs_to"`
}

func (p FeedPost) AuditLabel() string { return p.Title }

// inAudience holds when the users row is in the audience of the feed_posts row. It is the one
// definition behind both the member feed and the email broadcast, so the two never disagree.
// Archived accounts are never in it: they asked to leave and can't sign in anyway.
const inAudience = `users.role = 'member' and users.status = 'active' and (
	feed_posts.audience = 'all'
	or (feed_posts.audience = 'active' and exists (
		select 1 from subscriptions s where s.user_id = users.id and s.status in ('active','past_due')))
	or (feed_posts.audience = 'former'
		and exists (select 1 from subscriptions s where s.user_id = users.id)
		and not exists (select 1 from subscriptions s where s.user_id = users.id
			and s.status in ('active','past_due','paused','pending')))
	or (feed_posts.audience = 'class' and exists (
		select 1 from bookings b where b.user_id = users.id and b.class_id = feed_posts.class_id and b.status = 'booked'))
)`

// VisibleTo keeps the published posts whose audience includes the member.
func VisibleTo(memberID int64) func(*model.Builder[FeedPost]) *model.Builder[FeedPost] {
	return func(q *model.Builder[FeedPost]) *model.Builder[FeedPost] {
		return q.WhereEq("published", true).
			WhereRaw(`exists (select 1 from users where users.id = ? and `+inAudience+`)`, memberID)
	}
}

// AudienceOf keeps the members a post is meant for.
func AudienceOf(postID int64) func(*model.Builder[User]) *model.Builder[User] {
	return func(q *model.Builder[User]) *model.Builder[User] {
		return q.WhereRaw(`exists (select 1 from feed_posts where feed_posts.id = ? and `+inAudience+`)`, postID)
	}
}

type EmailTemplate struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t EmailTemplate) AuditLabel() string { return "Modèle d'e-mail « " + t.Subject + " »" }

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
	Days         int64        `json:"days"`
	DropPercent  int64        `json:"drop_percent"`
	CooldownDays int64        `json:"cooldown_days"`
	TemplateKey  string       `json:"template_key"`
	Active       bool         `json:"active"`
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
