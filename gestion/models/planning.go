package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type ClassType struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Color              string    `json:"color" db:",default"`
	Description        string    `json:"description" db:",default"`
	DefaultCapacity    int64     `json:"default_capacity"`
	DefaultDurationMin int64     `json:"default_duration_min"`
	Archived           bool      `json:"archived" db:",default"`
	OpenToTrials       bool      `json:"open_to_trials"`
	WodReveal          string    `json:"wod_reveal" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (c ClassType) AuditLabel() string { return c.Name }

type ScheduleTemplate struct {
	ID          int64     `json:"id"`
	ClassTypeID int64     `json:"class_type_id"`
	Weekday     int64     `json:"weekday"`
	StartTime   string    `json:"start_time"`
	DurationMin int64     `json:"duration_min"`
	Capacity    int64     `json:"capacity"`
	CoachID     *int64    `json:"coach_id"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	ClassType *ClassType `json:"class_type,omitzero" model:"belongs_to"`
	Coach     *User      `json:"coach,omitzero" model:"belongs_to,foreign_key=coach_id"`
}

func (t ScheduleTemplate) AuditLabel() string {
	return weekdays[t.Weekday%7] + " " + t.StartTime
}

var weekdays = []string{"Dimanche", "Lundi", "Mardi", "Mercredi", "Jeudi", "Vendredi", "Samedi"}

type Class struct {
	ID           int64      `json:"id"`
	ClassTypeID  int64      `json:"class_type_id"`
	TemplateID   *int64     `json:"template_id"`
	TemplateDay  *date.Date `json:"template_day"`
	CoachID      *int64     `json:"coach_id"`
	AssistantID  *int64     `json:"assistant_id"`
	Title        string     `json:"title" db:",default"`
	StartsAt     time.Time  `json:"starts_at"`
	EndsAt       time.Time  `json:"ends_at"`
	Capacity     int64      `json:"capacity"`
	Notes        string     `json:"notes" db:",default"`
	CancelledAt  *time.Time `json:"cancelled_at"`
	CancelReason string     `json:"cancel_reason" db:",default"`
	Customized   bool       `json:"customized" db:",default"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	ClassType     *ClassType `json:"class_type,omitzero" model:"belongs_to"`
	Coach         *User      `json:"coach,omitzero" model:"belongs_to,foreign_key=coach_id"`
	Assistant     *User      `json:"assistant,omitzero" model:"belongs_to,foreign_key=assistant_id"`
	Bookings      []Booking  `json:"bookings,omitzero" model:"has_many"`
	BookingsCount *int       `json:"bookings_count,omitzero" model:"count"`
}

func (Class) TableName() string { return "classes" }

func (c Class) AuditLabel() string {
	label := c.StartsAt.In(paris).Format("02/01 15:04")
	if c.Title != "" {
		return c.Title + " " + label
	}
	if c.ClassType != nil {
		return c.ClassType.Name + " " + label
	}
	return "Cours du " + label
}

func (c Class) IsCancelled() bool { return c.CancelledAt != nil }

// ForMembers is the class as members see it: without the team's notes, and the coach's name only.
func (c Class) ForMembers() Class {
	c.Notes = ""
	c.Coach, c.Assistant = c.Coach.Card(), c.Assistant.Card()
	return c
}

var paris, _ = time.LoadLocation("Europe/Paris")

// WorkoutBlock is one part of a session, written as free text: its kind (warm-up, skill, WOD…),
// an optional format (For Time, AMRAP, EMOM…) and time cap...
type WorkoutBlock struct {
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	Format     string `json:"format,omitempty"`
	TimeCapMin *int64 `json:"time_cap_min,omitempty"`
	Content    string `json:"content"`
}

type WorkoutVisibility string

const (
	WorkoutDraft   WorkoutVisibility = "draft"   // only the managers and its author
	WorkoutCoaches WorkoutVisibility = "coaches" // the whole team, to prepare the class and the whiteboard
	WorkoutMembers WorkoutVisibility = "members" // also the members, from the box's reveal time
)

type Workout struct {
	ID          int64                   `json:"id"`
	Date        date.Date               `json:"date"`
	ClassTypeID *int64                  `json:"class_type_id"`
	ClassID     *int64                  `json:"class_id"`
	Title       string                  `json:"title" db:",default"`
	Focus       string                  `json:"focus" db:",default"`
	Blocks      db.JSON[[]WorkoutBlock] `json:"blocks" db:",default"`
	CoachNotes  string                  `json:"coach_notes" db:",default"`
	Visibility  WorkoutVisibility       `json:"visibility" db:",default"`
	AuthorID    *int64                  `json:"author_id"`
	ScoreType   *ScoreType              `json:"score_type"`
	ExerciseID  *int64                  `json:"exercise_id"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`

	ClassType *ClassType `json:"class_type,omitzero" model:"belongs_to"`
	Class     *Class     `json:"class,omitzero" model:"belongs_to"`
	Author    *User      `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}

// VisibleTo tells whether a member of the team may read the session: a draft stays between the
// managers and its author.
func (w Workout) VisibleTo(user *User) bool {
	return w.Visibility != WorkoutDraft || user.IsAdmin() || w.AuthorID != nil && *w.AuthorID == user.ID
}

// WorkoutsVisibleTo keeps the sessions the team member may read, as VisibleTo does.
func WorkoutsVisibleTo(user *User) func(*model.Builder[Workout]) *model.Builder[Workout] {
	return func(q *model.Builder[Workout]) *model.Builder[Workout] {
		if user.IsAdmin() {
			return q
		}
		return q.WhereRaw("(workouts.visibility <> 'draft' or workouts.author_id = ?)", user.ID)
	}
}

func (w Workout) AuditLabel() string {
	if w.Title != "" {
		return w.Title + " (" + w.Date.Format("02/01") + ")"
	}
	return "WOD du " + w.Date.Format("02/01")
}

// WorkoutTemplate is a session of the library, to start a day's programming from: a classic
// benchmark, or a format the box reuses. One tied to a catalogue exercise passes it on to the
// sessions taken from it, so that members' scores count in their records.
type WorkoutTemplate struct {
	ID         int64                   `json:"id"`
	Name       string                  `json:"name"`
	Category   string                  `json:"category" db:",default"`
	Focus      string                  `json:"focus" db:",default"`
	Blocks     db.JSON[[]WorkoutBlock] `json:"blocks" db:",default"`
	ScoreType  *ScoreType              `json:"score_type"`
	ExerciseID *int64                  `json:"exercise_id"`
	AuthorID   *int64                  `json:"author_id"`
	CreatedAt  time.Time               `json:"created_at"`
	UpdatedAt  time.Time               `json:"updated_at"`
}

func (t WorkoutTemplate) AuditLabel() string { return t.Name }

// The library's shelves: the Girls, the Heroes, the strength tests, and the box's own sessions.
var WorkoutTemplateCategories = []string{"girls", "heroes", "strength", "box"}
