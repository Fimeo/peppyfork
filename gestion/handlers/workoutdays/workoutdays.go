// Package workoutdays is the programming of one day: the day's classes grouped by class type, the
// session of each type and of the classes that have their own, and another day's sessions to start
// from.
package workoutdays

import (
	"app/actions"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Filters struct {
	From string `json:"depuis"`
}

// Locked is a session the user may not read (another coach's draft), so that the editor tells why
// its class type or class can't be programmed.
type Locked struct {
	ClassTypeID *int64 `json:"class_type_id"`
	ClassID     *int64 `json:"class_id"`
}

func Show(r *web.Request) *web.Response {
	day, err := date.Parse(r.PathValue("day"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	from, err := date.Parse(filters.From)
	if err != nil {
		from = day.AddDays(-7)
	}
	me := models.CurrentUser(r)
	loc := support.Location(r)

	classes, err := model.Query[models.Class]().With("class_type", "coach").WhereNull("cancelled_at").
		WhereGe("starts_at", day.In(loc)).WhereLt("starts_at", day.AddDays(1).In(loc)).OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range classes {
		classes[i].Coach = classes[i].Coach.Card()
	}
	all, err := model.Query[models.Workout]().With("class_type", "author").WhereEq("date", day).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	workouts, locked := []models.Workout{}, []Locked{}
	for _, w := range all {
		if !w.VisibleTo(me) {
			locked = append(locked, Locked{ClassTypeID: w.ClassTypeID, ClassID: w.ClassID})
			continue
		}
		w.Author = w.Author.Card()
		workouts = append(workouts, w)
	}
	sources, err := model.Query[models.Workout]().With("class_type", "class").Scope(models.WorkoutsVisibleTo(me)).
		WhereEq("date", from).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := []int64{0}
	for _, w := range workouts {
		ids = append(ids, w.ID)
	}
	media, err := actions.ListMedia(r, actions.TeamMedia(me).WhereIn("workout_id", ids), me)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.EnsureWorkoutLibrary(r); err != nil {
		return web.Fail(err)
	}
	library, err := model.Query[models.WorkoutTemplate]().OrderBy("category").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Day", inertia.Props{
		"day": day, "classes": classes, "workouts": workouts, "locked": locked, "types": options.Types,
		"from": from, "sources": sources, "media": media, "library": library,
	})
}
