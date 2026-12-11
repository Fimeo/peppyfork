// Package classes is the planning through the API: the published classes of a period, and one class
// with who comes, its session and the delays that apply to it.
package classes

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/handlers/api"
	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	period, err := r.Query[api.Period]()
	if err != nil {
		return web.Fail(err)
	}
	from, to, refused := period.Days(support.WeekStart(r, ""), 7, 42)
	if refused != nil {
		return refused
	}
	me := models.CurrentUser(r)
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := box.Location()
	visibleUntil := box.PlanningVisibleUntil(date.Now(r))

	found, err := model.Query[models.Class]().With("class_type", "coach").
		WhereGe("starts_at", from.In(loc)).WhereLt("starts_at", to.AddDays(1).In(loc)).
		WhereGroup(func(q *model.Builder[models.Class]) *model.Builder[models.Class] {
			return q.WhereLt("starts_at", visibleUntil).OrWhereRaw(
				"id in (select class_id from bookings where user_id = ? and status in ('booked','waitlist'))", me.ID)
		}).OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list, err := api.Classes(r, found, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": list, "visible_until": visibleUntil.UTC()})
}

type Detail struct {
	api.Class
	Attendees            []string     `json:"attendees"`
	Workout              *api.Workout `json:"workout"`
	WorkoutFocus         string       `json:"workout_focus"`
	LateCancellation     bool         `json:"late_cancellation"`
	CancellationDeadline time.Time    `json:"cancellation_deadline"`
	BookingOpensAt       *time.Time   `json:"booking_opens_at"`
	BookingClosesAt      time.Time    `json:"booking_closes_at"`
	Checkin              Checkin      `json:"checkin"`
}

type Checkin struct {
	OpensAt  time.Time `json:"opens_at"`
	ClosesAt time.Time `json:"closes_at"`
	Open     bool      `json:"open"`
}

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	id, _ := r.PathInt("class")
	class, err := model.Query[models.Class]().With("class_type", "coach").Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	presented, err := api.Classes(r, []models.Class{class}, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	detail := Detail{Class: presented[0]}
	if detail.Booking == nil && !class.StartsAt.Before(box.PlanningVisibleUntil(now)) {
		return web.Abort(http.StatusNotFound)
	}

	membership, err := actions.MembershipAt(r, me.ID, class.StartsAt)
	if err != nil {
		return web.Fail(err)
	}
	if membership.ShowAttendees {
		if detail.Attendees, err = attendeeNames(r, class.ID); err != nil {
			return web.Fail(err)
		}
	}
	day := date.Of(class.StartsAt.In(box.Location()))
	if membership.ShowWorkout {
		followed, err := actions.WorkoutOf(r, class)
		if err != nil {
			return web.Fail(err)
		}
		revealed := false
		if followed != nil && followed.Visibility == models.WorkoutMembers {
			if revealed, err = actions.WorkoutRevealed(r, *followed, now); err != nil {
				return web.Fail(err)
			}
			detail.WorkoutFocus = followed.Focus
		}
		if revealed {
			if err := model.Load(r, followed, "class_type"); err != nil {
				return web.Fail(err)
			}
			w, err := api.WorkoutOf(r, *followed, me.ID)
			if err != nil {
				return web.Fail(err)
			}
			detail.Workout = &w
		}
	}

	detail.CancellationDeadline = class.StartsAt.Add(-time.Duration(box.CancellationHours) * time.Hour)
	detail.LateCancellation = now.After(detail.CancellationDeadline)
	detail.BookingClosesAt = class.StartsAt.Add(-time.Duration(box.BookingClosesMinutes) * time.Minute)
	if box.BookingWindowDays > 0 {
		opens := day.AddDays(-int(box.BookingWindowDays)).In(box.Location()).UTC()
		detail.BookingOpensAt = &opens
	}
	checkin, err := features.On(r, features.Checkin)
	if err != nil {
		return web.Fail(err)
	}
	opens, closes := box.CheckinWindow(class)
	detail.Checkin = Checkin{OpensAt: opens, ClosesAt: closes, Open: checkin && !now.Before(opens) && !now.After(closes)}
	return web.JSON(detail)
}

// attendeeNames lists who comes by first name and initial, never their contact details.
func attendeeNames(r *web.Request, classID int64) ([]string, error) {
	bookings, err := model.Query[models.Booking]().With("user").WhereEq("class_id", classID).
		WhereEq("status", models.Booked).OrderBy("id").Get(r)
	if errors.Is(err, sql.ErrNoRows) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, b := range bookings {
		if b.User != nil {
			names = append(names, b.User.ShortName())
		}
	}
	return names, nil
}
