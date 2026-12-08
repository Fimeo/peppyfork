package classes

import (
	"context"
	"fmt"
	"strconv"
	"time"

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

type Form struct {
	ClassTypeID int64     `json:"class_type_id"`
	Day         date.Date `json:"date"`
	StartTime   string    `json:"start_time"`
	DurationMin int64     `json:"duration_min"`
	Capacity    int64     `json:"capacity"`
	CoachID     *int64    `json:"coach_id"`
	AssistantID *int64    `json:"assistant_id"`
	Title       string    `json:"title"`
	Notes       string    `json:"notes"`
	// NotifyMembers emails the people booked when the class moves; left out, they are told...
	NotifyMembers *bool `json:"notify_members"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClassTypeID, rule.Required, rule.Exists("class_types", "id")),
		rule.Field(&f.Day, rule.Required),
		rule.Field(&f.StartTime, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.DurationMin, rule.Required, rule.Min(10), rule.Max(480)),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&f.CoachID, rule.Exists("users", "id")),
		rule.Field(&f.AssistantID, rule.Exists("users", "id")),
		rule.Field(&f.Title, rule.Max(120)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func (f Form) times(r *web.Request) (time.Time, time.Time, error) {
	start, err := support.At(r, f.Day, f.StartTime)
	return start, start.Add(time.Duration(f.DurationMin) * time.Minute), err
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	start, end, err := form.times(r)
	if err != nil {
		return web.Fail(err)
	}
	class := models.Class{ClassTypeID: form.ClassTypeID, CoachID: form.CoachID, AssistantID: form.AssistantID,
		Title: form.Title, Notes: form.Notes, StartsAt: start, EndsAt: end, Capacity: form.Capacity}
	if err := model.Create(r, &class); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Cours ajouté au planning")
	return web.Redirect("/cours/" + strconv.FormatInt(class.ID, 10))
}

func Show(r *web.Request) *web.Response {
	class, err := model.Query[models.Class]().With("class_type", "coach", "assistant").Find(r, mustID(r))
	if err != nil {
		return web.Fail(err)
	}
	class.Coach, class.Assistant = class.Coach.Card(), class.Assistant.Card()
	bookings, err := model.Query[models.Booking]().With("user", "subscription.offer").
		WhereEq("class_id", class.ID).
		OrderByRaw("case status when 'booked' then 0 when 'waitlist' then 1 else 2 end, waitlist_position, created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := support.Location(r)
	day := date.Of(class.StartsAt.In(loc))
	workouts, err := model.Query[models.Workout]().WhereEq("date", day).WhereNe("visibility", models.WorkoutDraft).
		WhereGroup(func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.WhereEq("class_type_id", class.ClassTypeID).OrWhereRaw("class_type_id is null")
		}).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	late, err := actions.IsLateCancellation(r, class)
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	media, err := actions.ListMedia(r, actions.TeamMedia(me).WhereEq("class_id", class.ID), me)
	if err != nil {
		return web.Fail(err)
	}
	workoutMedia, err := actions.ListMedia(r, actions.TeamMedia(me).WhereIn("workout_id", workoutIDs(workouts)), me)
	if err != nil {
		return web.Fail(err)
	}
	taggable, err := actions.TaggablePeople(r, class.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Classes/Show", inertia.Props{
		"media":        media,
		"workoutMedia": workoutMedia,
		"taggable":     taggable,
		"session":      class,
		"bookings":     bookings,
		"workouts":     workouts,
		"types":        options.Types,
		"coaches":      options.Coaches,
		"prices":       map[string]int64{"dropin": box.DropinPriceCents, "trial": box.TrialPriceCents},
		"lateCancel":   late,
	})
}

func Update(r *web.Request) *web.Response {
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	start, end, err := form.times(r)
	if err != nil {
		return web.Fail(err)
	}
	grew := form.Capacity > class.Capacity
	movedFrom, told := class.StartsAt, 0
	// A class of the weekly template changed on what the slot sets no longer follows the slot...
	customized := class.Customized || class.TemplateID != nil && (form.ClassTypeID != class.ClassTypeID ||
		!sameID(form.CoachID, class.CoachID) || !start.Equal(class.StartsAt) || !end.Equal(class.EndsAt) ||
		form.Capacity != class.Capacity)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &class, db.Values{
			"class_type_id": form.ClassTypeID, "coach_id": form.CoachID, "assistant_id": form.AssistantID,
			"title": form.Title, "notes": form.Notes, "starts_at": start, "ends_at": end, "capacity": form.Capacity,
			"customized": customized,
		}); err != nil {
			return err
		}
		if grew {
			if err := actions.PromoteWaitlist(ctx, class); err != nil {
				return err
			}
		}
		if form.NotifyMembers != nil && !*form.NotifyMembers {
			return nil
		}
		told, err = actions.NotifyClassMoved(ctx, class.ID, movedFrom)
		return err
	})
	message := "Cours mis à jour"
	if told > 0 {
		message += fmt.Sprintf(" : %d personne(s) prévenue(s) du nouvel horaire", told)
	}
	return support.Outcome(r, err, message)
}

func workoutIDs(workouts []models.Workout) []int64 {
	ids := make([]int64, len(workouts))
	for i, w := range workouts {
		ids[i] = w.ID
	}
	return ids
}

func mustID(r *web.Request) int64 {
	id, _ := r.PathInt("class")
	return id
}

func sameID(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
