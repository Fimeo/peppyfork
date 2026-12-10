// Package bookings lets members list, make and cancel their own bookings through the API, under the
// same rules as their space on the web.
package bookings

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	api.Period
	Status string `json:"status"`
}

type Entry struct {
	api.Booking
	Class api.Class `json:"class"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	today := date.TodayIn(r, support.Location(r))
	from, to, refused := filters.Days(today.AddDays(-90), 151, 6*366)
	if refused != nil {
		return refused
	}
	statuses := []models.BookingStatus{models.Booked, models.Waitlisted}
	if filters.Status == "all" {
		statuses = append(statuses, models.Cancelled, models.LateCancel)
	}
	loc := support.Location(r)
	bookings, err := model.Query[models.Booking]().With("class.class_type", "class.coach").
		WhereEq("user_id", models.CurrentUser(r).ID).WhereIn("status", statuses).
		WhereRaw("class_id in (select id from classes where starts_at >= ? and starts_at < ?)", from.In(loc), to.AddDays(1).In(loc)).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	slices.SortStableFunc(bookings, func(a, b models.Booking) int {
		return a.Class.StartsAt.Compare(b.Class.StartsAt)
	})
	list := make([]Entry, 0, len(bookings))
	for _, b := range bookings {
		if b.Class == nil {
			continue
		}
		list = append(list, Entry{Booking: *api.BookingOf(b), Class: api.ClassOf(*b.Class)})
	}
	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	booking, err := actions.BookMember(r, class, *models.CurrentUser(r), actions.BookOptions{SelfService: true})
	if err != nil {
		return web.Fail(err)
	}
	message := "C'est réservé, à bientôt à la box !"
	if booking.Status == models.Waitlisted {
		message = "Cours complet : tu es sur la liste d'attente"
	}
	return web.Created(map[string]any{"booking": api.BookingOf(booking), "message": message})
}

func Destroy(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	late, err := actions.CancelOwnBooking(r, booking, *models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	cancelled, err := model.Find[models.Booking](r, booking.ID)
	if err != nil {
		return web.Fail(err)
	}
	message := "Réservation annulée"
	if late {
		message = "Réservation annulée (hors délai : la séance est décomptée)"
	}
	return web.JSON(map[string]any{"booking": api.BookingOf(cancelled), "late": late, "message": message})
}
