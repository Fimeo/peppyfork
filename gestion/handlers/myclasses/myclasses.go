// Package myclasses is the member's planning: the week's classes, and one class with its session
// and who comes, as far as the member's subscription allows...
package myclasses

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Week string `json:"semaine"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	monday := support.WeekStart(r, filters.Week)
	loc := support.Location(r)
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	visibleUntil := box.PlanningVisibleUntil(now)

	classes, err := model.Query[models.Class]().With("class_type", "coach").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).
		WhereGe("starts_at", monday.In(loc)).WhereLt("starts_at", monday.AddDays(7).In(loc)).
		WhereLt("starts_at", visibleUntil).OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range classes {
		classes[i] = classes[i].ForMembers()
	}
	mine, err := model.Query[models.Booking]().WhereEq("user_id", me.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).
		WhereIn("class_id", classIDs(classes)).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	membership, err := actions.MembershipAt(r, me.ID, now)
	if err != nil {
		return web.Fail(err)
	}
	// The theme of each class's session, which members may know ahead of its detail.
	focus := map[int64]string{}
	if membership.ShowWorkout {
		followed, err := actions.ClassWorkouts(r, classes)
		if err != nil {
			return web.Fail(err)
		}
		for id, w := range followed {
			if w.Visibility == models.WorkoutMembers && w.Focus != "" {
				focus[id] = w.Focus
			}
		}
	}
	return inertia.Render("MySpace/Planning", inertia.Props{
		"week": monday, "classes": classes, "bookings": mine, "membership": membership, "rules": rules(box), "focus": focus,
		"publication": map[string]any{
			"visible_until": visibleUntil, "next": box.NextPlanningPublication(now),
		},
	})
}

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	found, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	class, err := model.Query[models.Class]().With("class_type", "coach").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).Find(r, found.ID)
	if err != nil {
		return web.Fail(err)
	}
	class = class.ForMembers()
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	membership, err := actions.MembershipAt(r, me.ID, class.StartsAt)
	if err != nil {
		return web.Fail(err)
	}
	var mine *models.Booking
	booking, err := model.Query[models.Booking]().WhereEq("class_id", class.ID).WhereEq("user_id", me.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).First(r)
	switch {
	case err == nil:
		mine = &booking
	case !errors.Is(err, sql.ErrNoRows):
		return web.Fail(err)
	case !class.StartsAt.Before(box.PlanningVisibleUntil(date.Now(r))):
		return web.Abort(http.StatusNotFound)
	}

	workouts, focus := []models.Workout{}, ""
	if membership.ShowWorkout {
		followed, err := actions.WorkoutOf(r, class)
		if err != nil {
			return web.Fail(err)
		}
		if followed != nil && followed.Visibility == models.WorkoutMembers {
			revealed, err := actions.WorkoutRevealed(r, *followed, date.Now(r))
			if err != nil {
				return web.Fail(err)
			}
			if revealed {
				followed.CoachNotes = ""
				workouts = append(workouts, *followed)
			} else {
				focus = followed.Focus
			}
		}
	}
	attendees := []string{}
	if membership.ShowAttendees {
		attendees, err = attendeeNames(r, class.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	late, err := actions.IsLateCancellation(r, class)
	if err != nil {
		return web.Fail(err)
	}
	photos, err := classPhotos(r, me, class, workouts, membership)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Class", inertia.Props{
		"session": class, "booking": mine, "membership": membership, "workouts": workouts, "focus": focus,
		"attendees": attendees, "late_cancellation": late, "rules": rules(box), "photos": photos,
	})
}

// classPhotos are the class's photos and its WOD's that the member may see, whether they may add
// some, and whom they may tag: who came with them, if their formula shows who comes.
func classPhotos(r *web.Request, me *models.User, class models.Class, workouts []models.Workout, membership actions.Membership) (map[string]any, error) {
	visible, err := actions.MemberMedia(r, me.ID)
	if err != nil {
		return nil, err
	}
	media, err := actions.ListMedia(r, visible.WhereEq("class_id", class.ID), me)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(workouts))
	for i, w := range workouts {
		ids[i] = w.ID
	}
	visible, err = actions.MemberMedia(r, me.ID)
	if err != nil {
		return nil, err
	}
	workoutMedia, err := actions.ListMedia(r, visible.WhereIn("workout_id", ids), me)
	if err != nil {
		return nil, err
	}
	canAdd := actions.CheckMemberPhotos(r, me.ID, class, 1) == nil
	taggable := []actions.TaggablePerson{}
	came, err := actions.CameTo(r, class.ID, me.ID)
	if err != nil {
		return nil, err
	}
	if came && membership.ShowAttendees {
		if taggable, err = actions.ClassmatesToTag(r, class.ID); err != nil {
			return nil, err
		}
	}
	return map[string]any{"class": media, "workout": workoutMedia, "can_add": canAdd, "taggable": taggable}, nil
}

// attendeeNames lists who comes by first name and initial, never their contact details...
func attendeeNames(r *web.Request, classID int64) ([]string, error) {
	bookings, err := model.Query[models.Booking]().With("user").WhereEq("class_id", classID).
		WhereEq("status", models.Booked).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(bookings))
	for _, b := range bookings {
		if b.User == nil {
			continue
		}
		names = append(names, b.User.ShortName())
	}
	return names, nil
}

func rules(box models.BoxSettings) map[string]any {
	return map[string]any{
		"booking_window_days": box.BookingWindowDays, "booking_closes_minutes": box.BookingClosesMinutes,
		"cancellation_hours": box.CancellationHours, "waitlist_enabled": box.WaitlistEnabled,
	}
}

func classIDs(classes []models.Class) []int64 {
	ids := make([]int64, len(classes))
	for i, c := range classes {
		ids[i] = c.ID
	}
	return ids
}
