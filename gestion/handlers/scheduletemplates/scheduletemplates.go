package scheduletemplates

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	templates, err := model.Query[models.ScheduleTemplate]().With("class_type", "coach").
		OrderBy("weekday").OrderBy("start_time").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.ClassType]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Planning/Templates", inertia.Props{
		"templates": templates,
		"types":     types,
		"coaches":   options.Coaches,
	})
}

type Form struct {
	ClassTypeID int64  `json:"class_type_id"`
	Weekday     int64  `json:"weekday"`
	StartTime   string `json:"start_time"`
	DurationMin int64  `json:"duration_min"`
	Capacity    int64  `json:"capacity"`
	CoachID     *int64 `json:"coach_id"`
	Active      bool   `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClassTypeID, rule.Required, rule.Exists("class_types", "id")),
		rule.Field(&f.Weekday, rule.Required, rule.Between(1, 7)),
		rule.Field(&f.StartTime, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.DurationMin, rule.Required, rule.Min(10), rule.Max(480)),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&f.CoachID, rule.Exists("users", "id")),
	)
}

func (f Form) values() db.Values {
	return db.Values{"class_type_id": f.ClassTypeID, "weekday": f.Weekday, "start_time": f.StartTime,
		"duration_min": f.DurationMin, "capacity": f.Capacity, "coach_id": f.CoachID, "active": f.Active}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	t := models.ScheduleTemplate{ClassTypeID: form.ClassTypeID, Weekday: form.Weekday, StartTime: form.StartTime,
		DurationMin: form.DurationMin, Capacity: form.Capacity, CoachID: form.CoachID, Active: form.Active}
	return support.Outcome(r, model.Create(r, &t), "Créneau ajouté au planning type")
}

func Update(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.ScheduleTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &t, form.values()), "Créneau modifié (pour les prochaines générations)")
}

func Destroy(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.ScheduleTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &t), "Créneau retiré du planning type")
}
