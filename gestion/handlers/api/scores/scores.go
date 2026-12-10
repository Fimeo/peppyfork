// Package scores lets a member note their score on a WOD through the API. It is changed or removed
// afterwards like any of their performances.
package scores

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/mywodscores"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[mywodscores.Form]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := actions.ScoreWorkout(r, *models.CurrentUser(r), w, form.Score())
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"performance": api.PerformanceOf(p), "message": "Score enregistré, bravo !"})
}
