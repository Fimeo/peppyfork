package whiteboards

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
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
	// The board is shown in the box, to the members too: only what they may see...
	media, err := actions.ListMedia(r, model.Query[models.Media]().WhereEq("media.date", day).
		WhereEq("media.visibility", models.MediaMembers).
		WhereRaw("(media.workout_id in (select id from workouts where visibility <> 'draft') or media.class_id in (select id from classes where cancelled_at is null))"),
		models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Board", inertia.Props{"day": day, "workouts": workouts, "media": media})
}
