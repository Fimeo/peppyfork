package reminders

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type RuleView struct {
	models.ReminderRule
	Targets []actions.Target `json:"targets"`
	Sent30  int              `json:"sent_30"`
}

func Index(r *web.Request) *web.Response {
	rules, err := model.Query[models.ReminderRule]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views := make([]RuleView, 0, len(rules))
	for _, rule := range rules {
		targets, err := actions.Targets(r, rule)
		if err != nil {
			return web.Fail(err)
		}
		sent, err := model.Query[models.ReminderLog]().WhereEq("reminder_rule_id", rule.ID).
			WhereRaw("created_at >= now() - interval '30 days'").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		views = append(views, RuleView{ReminderRule: rule, Targets: targets, Sent30: sent})
	}
	templates, err := model.Query[models.EmailTemplate]().OrderBy("key").Pluck[string](r, "key")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Communication/Reminders", inertia.Props{"rules": views, "templates": templates})
}

type Form struct {
	Name         string              `json:"name"`
	Kind         models.ReminderKind `json:"kind"`
	Days         int64               `json:"days"`
	DropPercent  int64               `json:"drop_percent"`
	CooldownDays int64               `json:"cooldown_days"`
	TemplateKey  string              `json:"template_key"`
	Active       bool                `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.Inactive, models.FrequencyDrop, models.Expiring, models.TrialFollowup, models.BirthdayGreets)),
		rule.Field(&f.Days, rule.Min(0), rule.Max(365)),
		rule.Field(&f.DropPercent, rule.Min(0), rule.Max(100)),
		rule.Field(&f.CooldownDays, rule.Min(0), rule.Max(730)),
		rule.Field(&f.TemplateKey, rule.Required, rule.Exists("email_templates", "key")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	rule := models.ReminderRule{Name: form.Name, Kind: form.Kind, Days: form.Days, DropPercent: form.DropPercent,
		CooldownDays: form.CooldownDays, TemplateKey: form.TemplateKey, Active: form.Active}
	return support.Outcome(r, model.Create(r, &rule), "Règle de relance créée")
}

func Update(r *web.Request) *web.Response {
	rule, err := model.FromRoute[models.ReminderRule](r, "reminder")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &rule, db.Values{"name": form.Name, "kind": form.Kind, "days": form.Days,
		"drop_percent": form.DropPercent, "cooldown_days": form.CooldownDays, "template_key": form.TemplateKey,
		"active": form.Active}), "Règle de relance modifiée")
}
