// Package mywods shows a member a WOD they may score: the session, their score, and the day's
// leaderboard when their formula lets them see who comes.
package mywods

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Show(r *web.Request) *web.Response {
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
	w.CoachNotes = ""
	var mine *models.Performance
	score, err := model.Query[models.Performance]().WhereEq("workout_id", w.ID).WhereEq("user_id", me.ID).First(r)
	switch {
	case err == nil:
		mine = &score
	case !errors.Is(err, sql.ErrNoRows):
		return web.Fail(err)
	}
	membership, err := actions.MembershipAt(r, me.ID, w.Date.In(support.Location(r)))
	if err != nil {
		return web.Fail(err)
	}
	// Hidden rather than empty, so the page can tell the member why...
	var leaderboard any
	if membership.ShowAttendees {
		if leaderboard, err = actions.Leaderboard(r, w.ID, me.ID); err != nil {
			return web.Fail(err)
		}
	}
	photos, err := wodPhotos(r, me, w)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Wod", inertia.Props{"workout": w, "score": mine, "leaderboard": leaderboard, "photos": photos})
}

// wodPhotos are the WOD's own photos and those of its day's classes of its class type.
func wodPhotos(r *web.Request, me *models.User, w models.Workout) (map[string]any, error) {
	visible, err := actions.MemberMedia(r, me.ID)
	if err != nil {
		return nil, err
	}
	own, err := actions.ListMedia(r, visible.WhereEq("workout_id", w.ID), me)
	if err != nil {
		return nil, err
	}
	visible, err = actions.MemberMedia(r, me.ID)
	if err != nil {
		return nil, err
	}
	day, err := actions.ListMedia(r, actions.OfDayAndType(visible, w.Date, w.ClassTypeID).WhereNotNull("media.class_id"), me)
	if err != nil {
		return nil, err
	}
	return map[string]any{"workout": own, "day": day}, nil
}
