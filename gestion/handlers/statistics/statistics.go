// Package statistics shows the box's figures over a period, compared with the period before:
// revenue and forecast, recurring revenue, member flow, classes and attendance.
package statistics

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
)

// Filters picks the period: a month, quarter or year around Day (today by default), or the
// custom days from Day to To.
type Filters struct {
	Kind string `json:"periode"`
	Day  string `json:"du"`
	To   string `json:"au"`
}

// Periods reads the period asked for and the one to compare it with: the month, quarter or year
// before, or as many days just before a custom period. A custom period spans at most three years.
func (f Filters) Periods(today date.Date) (kind string, p, prev actions.Period) {
	day, err := date.Parse(f.Day)
	if err != nil {
		day = today
	}
	month := date.Date{Year: day.Year, Month: day.Month, Day: 1}
	switch f.Kind {
	case "trimestre":
		from := date.Date{Year: day.Year, Month: (day.Month-1)/3*3 + 1, Day: 1}
		return f.Kind, actions.Period{From: from, Until: from.AddMonths(3)}, actions.Period{From: from.AddMonths(-3), Until: from}
	case "annee":
		from := date.Date{Year: day.Year, Month: 1, Day: 1}
		return f.Kind, actions.Period{From: from, Until: from.AddYears(1)}, actions.Period{From: from.AddYears(-1), Until: from}
	case "perso":
		if to, err := date.Parse(f.To); err == nil && !to.Before(day) && day.DaysUntil(to) <= 3*366 {
			days := day.DaysUntil(to) + 1
			return f.Kind, actions.Period{From: day, Until: to.AddDays(1)}, actions.Period{From: day.AddDays(-days), Until: day}
		}
	}
	return "mois", actions.Period{From: month, Until: month.AddMonths(1)}, actions.Period{From: month.AddMonths(-1), Until: month}
}

// Report reads the filters of the request and builds the report they ask for.
func Report(r *web.Request) (string, actions.StatsReport, error) {
	filters, err := r.Query[Filters]()
	if err != nil {
		return "", actions.StatsReport{}, err
	}
	now := date.Now(r)
	today := date.TodayIn(r, support.Location(r))
	kind, p, prev := filters.Periods(today)
	report, err := actions.Statistics(r, p, prev, today, now)
	return kind, report, err
}

func Index(r *web.Request) *web.Response {
	kind, report, err := Report(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Statistics/Index", inertia.Props{"kind": kind, "report": report, "today": date.TodayIn(r, support.Location(r))})
}
