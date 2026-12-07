package models

import (
	"sort"
	"time"

	"go.laravel.com/date"
)

// ScoreType says how a result is measured, in whole units: grams for a load, seconds for a time,
// metres for a distance, and rounds plus extra reps for an AMRAP.
type ScoreType string

const (
	ScoreLoad       ScoreType = "load"
	ScoreTime       ScoreType = "time"
	ScoreReps       ScoreType = "reps"
	ScoreDistance   ScoreType = "distance"
	ScoreRoundsReps ScoreType = "rounds_reps"
	ScoreCalories   ScoreType = "calories"
)

var ScoreTypes = []ScoreType{ScoreLoad, ScoreTime, ScoreReps, ScoreDistance, ScoreRoundsReps, ScoreCalories}

// LowerIsBetter holds for a time: every other score is better higher.
func (t ScoreType) LowerIsBetter() bool { return t == ScoreTime }

var ExerciseCategories = []string{"weightlifting", "strength", "gymnastics", "cardio", "benchmark", "other"}

type Exercise struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	ScoreType   ScoreType `json:"score_type"`
	Description string    `json:"description" db:",default"`
	Archived    bool      `json:"archived" db:",default"`
	AuthorID    *int64    `json:"author_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Performances      []Performance `json:"performances,omitzero" model:"has_many"`
	PerformancesCount *int          `json:"performances_count,omitzero" model:"count"`
}

func (e Exercise) AuditLabel() string { return e.Name }

// Performance is one result of a member: on an exercise of the catalogue, or as their score on a
// day's WOD. EnteredByID is whoever typed it, the member or a coach.
type Performance struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	ExerciseID  *int64    `json:"exercise_id"`
	WorkoutID   *int64    `json:"workout_id"`
	Date        date.Date `json:"date"`
	ScoreType   ScoreType `json:"score_type"`
	Value       int64     `json:"value"`
	Reps        int64     `json:"reps" db:",default"`
	RX          bool      `json:"rx" db:"rx"`
	Note        string    `json:"note" db:",default"`
	EnteredByID *int64    `json:"entered_by_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	IsRecord bool `json:"is_record" db:"-"`

	Exercise  *Exercise `json:"exercise,omitzero" model:"belongs_to"`
	Workout   *Workout  `json:"workout,omitzero" model:"belongs_to"`
	EnteredBy *User     `json:"entered_by,omitzero" model:"belongs_to,foreign_key=entered_by_id"`
}

// Beats tells whether p is a better result than other: RX before scaled, then the score in the
// direction of its type. An equal score doesn't beat, so the first to reach it keeps the record.
func (p Performance) Beats(other Performance) bool {
	if p.RX != other.RX {
		return p.RX
	}
	if p.Value != other.Value {
		if p.ScoreType.LowerIsBetter() {
			return p.Value < other.Value
		}
		return p.Value > other.Value
	}
	return p.Reps > other.Reps
}

// MarkRecords flags each member's best result on each exercise, the personal records. The results
// must come in the order they were achieved.
func MarkRecords(performances []Performance) {
	type key struct{ user, exercise int64 }
	best := map[key]int{}
	for i, p := range performances {
		performances[i].IsRecord = false
		if p.ExerciseID == nil {
			continue
		}
		k := key{p.UserID, *p.ExerciseID}
		if j, ok := best[k]; !ok || p.Beats(performances[j]) {
			best[k] = i
		}
	}
	for _, i := range best {
		performances[i].IsRecord = true
	}
}

// Rank orders the scores of one WOD from the best, the first to reach a score keeping its place.
func Rank(scores []Performance) {
	sort.SliceStable(scores, func(i, j int) bool { return scores[i].Beats(scores[j]) })
}
