package scheduletemplates

import (
	"context"
	"fmt"

	"go.laravel.com/date"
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

func Index(r *web.Request) *web.Response {
	templates, err := model.Query[models.ScheduleTemplate]().With("class_type", "coach").
		OrderBy("weekday").OrderBy("start_time").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range templates {
		templates[i].Coach = templates[i].Coach.Card()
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
	// ApplyToUpcoming also changes the classes already generated from the slot, except those
	// changed by hand...
	ApplyToUpcoming bool `json:"apply_to_upcoming"`
	// NotifyMembers emails the people booked on the classes that move; left out, they are told...
	NotifyMembers *bool `json:"notify_members"`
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
	if err := model.Create(r, &t); err != nil {
		return web.Fail(err)
	}
	if !form.ApplyToUpcoming || !t.Active {
		return support.Done(r, "Créneau ajouté au planning type")
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	created, err := actions.GenerateClasses(r, date.TodayIn(r, box.Location()), box.PlanningWeeksAhead())
	return support.Outcome(r, err, fmt.Sprintf("Créneau ajouté au planning type : %d séance(s) créée(s)", created))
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
	if err := model.Update(r, &t, form.values()); err != nil {
		return web.Fail(err)
	}
	if !form.ApplyToUpcoming {
		return support.Done(r, "Créneau modifié : il s'appliquera aux prochaines séances générées")
	}
	changes, err := actions.ApplySlotToUpcomingClasses(r, t, form.NotifyMembers == nil || *form.NotifyMembers)
	return support.Outcome(r, err, "Créneau modifié : "+changes.String())
}

type Removal struct {
	ApplyToUpcoming bool `json:"apply_to_upcoming"`
}

func Destroy(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.ScheduleTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	removal, err := r.Validate[Removal]()
	if err != nil {
		return web.Fail(err)
	}
	message := "Créneau retiré du planning type"
	err = db.Transaction(r, func(ctx context.Context) error {
		if removal.ApplyToUpcoming {
			t.Active = false
			changes, err := actions.ApplySlotToUpcomingClasses(ctx, t, false)
			if err != nil {
				return err
			}
			message += " : " + changes.String()
		}
		return model.Delete(ctx, &t)
	})
	return support.Outcome(r, err, message)
}
