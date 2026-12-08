// Package scores lets a member note their score on a WOD through the API. It is changed or removed
// afterwards like any of their performances.
package scores

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/mywodscores"
	"app/models"
)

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
	form, err := r.Validate[mywodscores.Form]()
	if err != nil {
		return web.Fail(err)
	}
	scored, err := model.Query[models.Performance]().WhereEq("workout_id", w.ID).WhereEq("user_id", me.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if scored {
		return web.Fail(actions.Refusal{Message: "Ton score sur ce WOD est déjà noté : modifie-le plutôt"})
	}
	p := models.Performance{UserID: me.ID, WorkoutID: &w.ID, Date: w.Date, ScoreType: *w.ScoreType, Value: form.Value,
		Reps: form.Reps, RX: form.RX, Note: form.Note, EnteredByID: &me.ID}
	if _, err := actions.LogPerformance(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"performance": api.PerformanceOf(p), "message": "Score enregistré, bravo !"})
}
