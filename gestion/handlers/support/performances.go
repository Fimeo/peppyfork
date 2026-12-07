package support

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// PerformanceForm is a result typed by a member or a coach: on an exercise of the catalogue when
// it is logged, its score and date alone when it is changed.
type PerformanceForm struct {
	ExerciseID int64     `json:"exercise_id"`
	Date       date.Date `json:"date"`
	Value      int64     `json:"value"`
	Reps       int64     `json:"reps"`
	RX         bool      `json:"rx"`
	Note       string    `json:"note"`
}

func (f *PerformanceForm) Rules(r *web.Request) (validation.Rules, error) {
	exercise := []validation.Rule{rule.Required, rule.Exists("exercises", "id")}
	if r.Method != http.MethodPost {
		exercise = nil
	}
	return validation.For(f,
		rule.Field(&f.ExerciseID, exercise...),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Value, rule.Between(0, 100_000_000)),
		rule.Field(&f.Reps, rule.Between(0, 100_000)),
		rule.Field(&f.Note, rule.Max(500)),
	), nil
}

func (f PerformanceForm) Performance() models.Performance {
	return models.Performance{Date: f.Date, Value: f.Value, Reps: f.Reps, RX: f.RX, Note: f.Note}
}

// LogPerformance saves a member's result on an exercise, noting who typed it, and cheers a record.
func LogPerformance(r *web.Request, memberID int64, form PerformanceForm) *web.Response {
	exercise, err := model.Find[models.Exercise](r, form.ExerciseID)
	if err != nil {
		return web.Fail(err)
	}
	if exercise.Archived {
		return Refuse(r, "Ce mouvement n'est plus au catalogue")
	}
	p := form.Performance()
	p.UserID, p.ExerciseID, p.ScoreType, p.EnteredByID = memberID, &exercise.ID, exercise.ScoreType, &models.CurrentUser(r).ID
	record, err := actions.LogPerformance(r, &p)
	message := "Performance enregistrée"
	if record {
		message = "Nouveau record personnel sur " + exercise.Name + " !"
	}
	return Outcome(r, err, message)
}
