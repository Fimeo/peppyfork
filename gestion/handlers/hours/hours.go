package hours

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Month   string `json:"mois"`
	CoachID int64  `json:"coach"`
}

// Period reads the month to report on, the current one by default, and whose hours the user may see.
func (f Filters) Period(r *web.Request) (time.Time, time.Time, int64) {
	start, err := time.ParseInLocation("2006-01", f.Month, support.Location(r))
	if err != nil {
		start = date.FirstOfMonth(date.Now(r).In(support.Location(r)))
	}
	coachID := f.CoachID
	if user := models.CurrentUser(r); !user.IsAdmin() {
		coachID = user.ID
	}
	return start, start.AddDate(0, 1, 0), coachID
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	from, to, coachID := filters.Period(r)
	report, err := actions.HoursReport(r, from, to, coachID)
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.CoachTimeEntry]().With("coach").WhereGe("date", date.Of(from)).WhereLt("date", date.Of(to))
	if coachID != 0 {
		q = q.WhereEq("coach_id", coachID)
	}
	entries, err := q.OrderByRaw("date desc, id desc").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	cq := model.Query[models.Class]().With("class_type", "coach", "assistant").
		WhereGe("starts_at", from).WhereLt("starts_at", to).WhereRaw("cancelled_at is null")
	if coachID != 0 {
		cq = cq.WhereRaw("(coach_id = ? or assistant_id = ?)", coachID, coachID)
	}
	classes, err := cq.OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Team/Hours", inertia.Props{
		"month": from.Format("2006-01"), "coachId": filters.CoachID, "report": report, "entries": entries,
		"classes": classes, "coaches": options.Coaches,
	})
}
