package workoutcopies

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// Form copies the programming of the week starting From onto the week starting To...
type Form struct {
	From date.Date `json:"from"`
	To   date.Date `json:"to"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.From, rule.Required), rule.Field(&f.To, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	from, to := support.WeekStart(r, form.From.Format("2006-01-02")), support.WeekStart(r, form.To.Format("2006-01-02"))
	n, err := actions.CopyWeekProgramming(r, from, to, models.CurrentUser(r).ID)
	return support.Outcome(r, err, fmt.Sprintf("%d séance(s) copiée(s) en brouillon", n))
}
