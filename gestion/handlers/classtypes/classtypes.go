package classtypes

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Name               string `json:"name"`
	Color              string `json:"color"`
	Description        string `json:"description"`
	DefaultCapacity    int64  `json:"default_capacity"`
	DefaultDurationMin int64  `json:"default_duration_min"`
	Archived           bool   `json:"archived"`
	OpenToTrials       bool   `json:"open_to_trials"`
	WodReveal          string `json:"wod_reveal"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Color, rule.Required, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.DefaultCapacity, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&f.DefaultDurationMin, rule.Required, rule.Min(10), rule.Max(480)),
		rule.Field(&f.WodReveal, rule.In(append([]string{""}, actions.RevealRules...)...)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	t := models.ClassType{Name: form.Name, Color: form.Color, Description: form.Description,
		DefaultCapacity: form.DefaultCapacity, DefaultDurationMin: form.DefaultDurationMin, OpenToTrials: form.OpenToTrials, WodReveal: form.WodReveal}
	return support.Outcome(r, model.Create(r, &t), "Type de cours créé")
}

func Update(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.ClassType](r, "type")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &t, db.Values{"name": form.Name, "color": form.Color, "description": form.Description,
		"default_capacity": form.DefaultCapacity, "default_duration_min": form.DefaultDurationMin, "archived": form.Archived,
		"open_to_trials": form.OpenToTrials, "wod_reveal": form.WodReveal}), "Type de cours modifié")
}
