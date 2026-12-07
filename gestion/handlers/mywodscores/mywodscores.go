// Package mywodscores lets a member note their score on a WOD they did. It is changed or removed
// afterwards like any of their performances.
package mywodscores

import (
	"net/http"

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

func Store(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := actions.CanScore(r, me.ID, w)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	scored, err := model.Query[models.Performance]().WhereEq("workout_id", w.ID).WhereEq("user_id", me.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if scored {
		return support.Refuse(r, "Ton score sur ce WOD est déjà noté : modifie-le plutôt")
	}
	p := models.Performance{UserID: me.ID, WorkoutID: &w.ID, Date: w.Date, ScoreType: *w.ScoreType, Value: form.Value,
		Reps: form.Reps, RX: form.RX, Note: form.Note, EnteredByID: &me.ID}
	_, err = actions.LogPerformance(r, &p)
	return support.Outcome(r, err, "Score enregistré, bravo !")
}
