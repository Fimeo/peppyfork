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

// Slot is a class of the day, with the session it follows, for the board to tell which session
// goes with which class.
type Slot struct {
	ClassID   int64  `json:"class_id"`
	StartsAt  string `json:"starts_at"`
	WorkoutID *int64 `json:"workout_id"`
}

// Show displays a day's sessions in large print, for the coaches to copy on the whiteboard or
// to show on a screen in the box...
func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	loc := support.Location(r)
	day, err := date.Parse(filters.Day)
	if err != nil {
		day = date.Of(date.Now(r).In(loc))
	}
	workouts, err := model.Query[models.Workout]().With("class_type").
		WhereEq("date", day).WhereNe("visibility", models.WorkoutDraft).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := model.Query[models.Class]().WhereNull("cancelled_at").
		WhereGe("starts_at", day.In(loc)).WhereLt("starts_at", day.AddDays(1).In(loc)).OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	followed, err := actions.ClassWorkouts(r, classes)
	if err != nil {
		return web.Fail(err)
	}
	slots := make([]Slot, len(classes))
	for i, c := range classes {
		slots[i] = Slot{ClassID: c.ID, StartsAt: c.StartsAt.In(loc).Format("15h04")}
		if w, ok := followed[c.ID]; ok && w.Visibility != models.WorkoutDraft {
			slots[i].WorkoutID = &w.ID
		}
	}
	// The board is shown in the box, to the members too: only what they may see...
	media, err := actions.ListMedia(r, model.Query[models.Media]().WhereEq("media.date", day).
		WhereEq("media.visibility", models.MediaMembers).
		WhereRaw("(media.workout_id in (select id from workouts where visibility <> 'draft') or media.class_id in (select id from classes where cancelled_at is null))"),
		models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Board", inertia.Props{"day": day, "workouts": workouts, "classes": slots, "media": media})
}
