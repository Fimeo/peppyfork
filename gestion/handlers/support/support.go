// Package support holds the few helpers every back-office handler shares.
package support

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Done sends the user back to the page they came from with a confirmation toast.
func Done(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "toast", message)
	return web.Back()
}

// Refuse sends the user back with an error toast, for business rules rather than form errors.
func Refuse(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "error", message)
	return web.Back()
}

// Location is the box's timezone, which every planning date is read in.
func Location(ctx context.Context) *time.Location {
	box, err := models.Box(ctx)
	if err != nil {
		loc, _ := time.LoadLocation("Europe/Paris")
		return loc
	}
	return box.Location()
}

// WeekStart returns the Monday of the week holding day, or of the current week.
func WeekStart(ctx context.Context, day string) date.Date {
	d, err := date.Parse(day)
	if err != nil {
		d = date.Of(date.Now(ctx).In(Location(ctx)))
	}
	for d.Weekday() != time.Monday {
		d = d.AddDays(-1)
	}
	return d
}

// At turns a calendar day and an "HH:MM" time into an instant in the box's timezone.
func At(ctx context.Context, day date.Date, hhmm string) (time.Time, error) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(day.Year, day.Month, day.Day, t.Hour(), t.Minute(), 0, 0, Location(ctx)), nil
}

// Outcome answers a write: a toast when it worked, the rule's message when the box's rules
// refused it, and an error page for anything unexpected.
func Outcome(r *web.Request, err error, message string) *web.Response {
	if err == nil {
		return Done(r, message)
	}
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return Refuse(r, refusal.Message)
	}
	return web.Fail(err)
}

// Paris is the default timezone, for code that runs before the box settings matter.
func Paris() *time.Location {
	loc, _ := time.LoadLocation("Europe/Paris")
	return loc
}
