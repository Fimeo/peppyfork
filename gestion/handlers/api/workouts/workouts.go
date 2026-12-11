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
	visible, err := revealedTo(r, me.ID, found)
	if err != nil {
		return web.Fail(err)
	}
	list, err := api.Workouts(r, visible, me.ID)
	if err != nil {
		return web.Fail(err)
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
	visible, err := revealedTo(r, me.ID, []models.Workout{w})
	if err != nil {
		return web.Fail(err)
	}
	if len(visible) == 0 {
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

// revealedTo keeps the sessions the member may read: published to members, past their reveal time,
// and shown by their formula, or ones they may score because they came.
func revealedTo(r *web.Request, memberID int64, workouts []models.Workout) ([]models.Workout, error) {
	visible := []models.Workout{}
	if len(workouts) == 0 {
		return visible, nil
	}
	box, err := models.Box(r)
	if err != nil {
		return nil, err
	}
	from, to := workouts[0].Date, workouts[0].Date
	for _, w := range workouts {
		if w.Date.Before(from) {
			from = w.Date
		}
		if w.Date.After(to) {
			to = w.Date
		}
	}
	scoreable, err := actions.ScoreableWorkouts(r, memberID, from, to)
	if err != nil {
		return nil, err
	}
	revealed, err := actions.RevealedWorkouts(r, workouts, date.Now(r))
	if err != nil {
		return nil, err
	}
	shows := map[date.Date]bool{}
	for _, w := range workouts {
		if w.Visibility != models.WorkoutMembers {
			continue
		}
		shown, known := shows[w.Date]
		if !known {
			membership, err := actions.MembershipAt(r, memberID, w.Date.In(box.Location()))
			if err != nil {
				return nil, err
			}
			shown, shows[w.Date] = membership.ShowWorkout, membership.ShowWorkout
		}
		shown = shown && revealed[w.ID]
		for _, s := range scoreable {
			shown = shown || s.ID == w.ID
		}
		if shown {
			visible = append(visible, w)
		}
	}
	return visible, nil
}
