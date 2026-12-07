// Package myperformances is the member's training log: their results on the box's catalogue with
// their personal records, and their scores on the WODs they did.
package myperformances

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	exercises, err := model.Query[models.Exercise]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	performances, err := actions.PerformanceHistory(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	today := date.TodayIn(r, support.Location(r))
	wods, err := actions.ScoreableWorkouts(r, me.ID, today.AddDays(-13), today)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Performances", inertia.Props{"exercises": exercises, "performances": performances, "wods": wods})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[support.PerformanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	return support.LogPerformance(r, models.CurrentUser(r).ID, form)
}

func Update(r *web.Request) *web.Response {
	p, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[support.PerformanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.UpdatePerformance(r, &p, form.Performance()), "Performance mise à jour")
}

func Destroy(r *web.Request) *web.Response {
	p, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &p), "Performance supprimée")
}

// own finds a result of the signed-in member, and nobody else's.
func own(r *web.Request) (models.Performance, error) {
	p, err := model.FromRoute[models.Performance](r, "performance")
	if err != nil {
		return p, err
	}
	if p.UserID != models.CurrentUser(r).ID {
		return p, &web.Error{Status: http.StatusNotFound}
	}
	return p, nil
}
