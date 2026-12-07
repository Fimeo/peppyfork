package whiteboards

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Day string `json:"jour"`
}

// Show displays a day's sessions in large print, for the coaches to copy on the whiteboard or
// to show on a screen in the box...
func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	day, err := date.Parse(filters.Day)
	if err != nil {
		day = date.Of(date.Now(r).In(support.Location(r)))
	}
	workouts, err := model.Query[models.Workout]().With("class_type").
		WhereEq("date", day).WhereNe("visibility", models.WorkoutDraft).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Board", inertia.Props{"day": day, "workouts": workouts})
}
