// Package mybookings lets members book and cancel their own classes, within their subscription's
// rules and the box's booking window...
package mybookings

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	booking, err := actions.BookMember(r, class, *models.CurrentUser(r), actions.BookOptions{SelfService: true})
	message := "C'est réservé, à bientôt à la box !"
	if err == nil && booking.Status == models.Waitlisted {
		message = "Cours complet : tu es sur la liste d'attente"
	}
	return support.Outcome(r, err, message)
}

func Destroy(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	late, err := actions.CancelOwnBooking(r, booking, *models.CurrentUser(r))
	message := "Réservation annulée"
	if late {
		message = "Réservation annulée (hors délai : la séance est décomptée)"
	}
	return support.Outcome(r, err, message)
}
