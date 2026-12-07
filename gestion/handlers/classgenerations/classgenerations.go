package classgenerations

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
)

type Form struct {
	Start date.Date `json:"start"`
	Weeks int       `json:"weeks"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Start, rule.Required),
		rule.Field(&f.Weeks, rule.Required, rule.Between(1, 12)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	created, err := actions.GenerateClasses(r, form.Start, form.Weeks)
	return support.Outcome(r, err, fmt.Sprintf("%d cours créés (les cours déjà présents sont conservés)", created))
}
