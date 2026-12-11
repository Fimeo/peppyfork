// Package mywodscores lets a member note their score on a WOD they did. It is changed or removed
// afterwards like any of their performances.
package mywodscores

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Value int64  `json:"value"`
	Reps  int64  `json:"reps"`
	RX    bool   `json:"rx"`
	Note  string `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Value, rule.Between(0, 100_000_000)),
		rule.Field(&f.Reps, rule.Between(0, 100_000)),
		rule.Field(&f.Note, rule.Max(500)),
	)
}

// Score is the form as the action takes it.
func (f Form) Score() actions.Score {
	return actions.Score{Value: f.Value, Reps: f.Reps, RX: f.RX, Note: f.Note}
}

func Store(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := actions.ScoreWorkout(r, *models.CurrentUser(r), w, form.Score())
	if err == nil && p.IsRecord {
		return support.Outcome(r, nil, "Nouveau record perso sur "+w.Title+", bravo !")
	}
	return support.Outcome(r, err, "Score enregistré, bravo !")
}
