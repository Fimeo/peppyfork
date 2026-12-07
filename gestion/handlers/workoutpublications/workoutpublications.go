// Package workoutpublications opens a whole week of programming at once: the drafts to the
// coaches, or everything to the members...
package workoutpublications

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Form struct {
	Week       date.Date                `json:"week"`
	Visibility models.WorkoutVisibility `json:"visibility"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Week, rule.Required),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.WorkoutCoaches, models.WorkoutMembers)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	monday := support.WeekStart(r, form.Week.Format("2006-01-02"))
	query := model.Query[models.Workout]().WhereGe("date", monday).WhereLt("date", monday.AddDays(7))
	if form.Visibility == models.WorkoutCoaches {
		query = query.WhereEq("visibility", models.WorkoutDraft)
	} else {
		query = query.WhereNe("visibility", models.WorkoutMembers)
	}
	n, err := query.Update(r, db.Values{"visibility": form.Visibility})
	who := map[models.WorkoutVisibility]string{models.WorkoutCoaches: "aux coachs", models.WorkoutMembers: "aux adhérents"}[form.Visibility]
	return support.Outcome(r, err, fmt.Sprintf("%d séance(s) visibles %s", n, who))
}
