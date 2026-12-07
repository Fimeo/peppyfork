package planning

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Week string `json:"semaine"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	monday := support.WeekStart(r, filters.Week)
	loc := support.Location(r)

	classes, err := model.Query[models.Class]().With("class_type", "coach").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).
		WhereGe("starts_at", monday.In(loc)).WhereLt("starts_at", monday.AddDays(7).In(loc)).
		OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range classes {
		classes[i].Coach = classes[i].Coach.Card()
	}
	waitlists, err := waitlistCounts(r, monday, loc)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Planning/Index", inertia.Props{
		"week":      monday,
		"classes":   classes,
		"waitlists": waitlists,
		"types":     options.Types,
		"coaches":   options.Coaches,
	})
}
