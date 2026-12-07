package timeentries

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Form struct {
	CoachID int64     `json:"coach_id"`
	Date    date.Date `json:"date"`
	Minutes int64     `json:"minutes"`
	Kind    string    `json:"kind"`
	Note    string    `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CoachID, rule.Required, model.Exists[models.User]().WhereGroup(models.ActiveStaff).Message("Choisis un membre de l'équipe.")),
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.Minutes, rule.Required, rule.Between(5, 960)),
		rule.Field(&f.Kind, rule.Required, rule.In("admin", "cleaning", "event", "training", "personal", "other")),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewCoachHours(form.CoachID)); err != nil {
		return web.Fail(err)
	}
	entry := models.CoachTimeEntry{CoachID: form.CoachID, Date: form.Date, Minutes: form.Minutes, Kind: form.Kind,
		Note: form.Note, AuthorID: &models.CurrentUser(r).ID}
	return support.Outcome(r, model.Create(r, &entry), "Temps ajouté")
}

func Destroy(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.CoachTimeEntry](r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewCoachHours(entry.CoachID)); err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &entry), "Temps supprimé")
}
