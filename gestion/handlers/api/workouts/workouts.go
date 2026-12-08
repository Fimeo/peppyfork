// Package workouts is the programming as members read it through the API: the sessions revealed to
// them, and one session with its leaderboard.
package workouts

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	period, err := r.Query[api.Period]()
	if err != nil {
		return web.Fail(err)
	}
	from, to, refused := period.Days(support.WeekStart(r, ""), 7, 42)
	if refused != nil {
		return refused
	}
	me := models.CurrentUser(r)
	found, err := model.Query[models.Workout]().With("class_type").WhereEq("visibility", models.WorkoutMembers).
		WhereGe("date", from).WhereLe("date", to).OrderBy("date").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := []api.Workout{}
	for _, w := range found {
		visible, err := revealed(r, w, me.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !visible {
			continue
		}
		presented, err := api.WorkoutOf(r, w, me.ID)
		if err != nil {
			return web.Fail(err)
		}
		list = append(list, presented)
	}
	return web.JSON(map[string]any{"data": list})
}

type Detail struct {
	api.Workout
	Leaderboard []actions.LeaderboardEntry `json:"leaderboard"`
}

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	id, _ := r.PathInt("workout")
	w, err := model.Query[models.Workout]().With("class_type").WhereEq("visibility", models.WorkoutMembers).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	visible, err := revealed(r, w, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !visible {
		return web.Abort(http.StatusNotFound)
	}
	presented, err := api.WorkoutOf(r, w, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	detail := Detail{Workout: presented}
	membership, err := actions.MembershipAt(r, me.ID, w.Date.In(support.Location(r)))
	if err != nil {
		return web.Fail(err)
	}
	if membership.ShowAttendees {
		if detail.Leaderboard, err = actions.Leaderboard(r, w.ID, me.ID); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(detail)
}

// revealed tells whether the member may read the session: published to members, past its reveal
// time, and shown by their formula, or one they may score because they came.
func revealed(r *web.Request, w models.Workout, memberID int64) (bool, error) {
	if w.Visibility != models.WorkoutMembers {
		return false, nil
	}
	box, err := models.Box(r)
	if err != nil {
		return false, err
	}
	if box.RevealsWorkout(w.Date, date.Now(r)) {
		membership, err := actions.MembershipAt(r, memberID, w.Date.In(box.Location()))
		if err != nil || membership.ShowWorkout {
			return membership.ShowWorkout, err
		}
	}
	return actions.CanScore(r, memberID, w)
}
