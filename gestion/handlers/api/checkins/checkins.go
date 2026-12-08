// Package checkins lets members check in through the API, with the entrance's QR code or their
// phone's position, as in their space on the web.
package checkins

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/checkins"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[checkins.Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Method == actions.CheckinQR {
		err = actions.VerifyQRCode(r, form.Expires, form.Signature)
	} else {
		err = actions.VerifyPosition(r, *form.Latitude, *form.Longitude, *form.Accuracy)
	}
	if err != nil {
		return web.Fail(err)
	}
	class, err := model.Query[models.Class]().With("class_type").Find(r, form.ClassID)
	if err != nil {
		return web.Fail(err)
	}
	booking, already, err := actions.CheckIn(r, class, *models.CurrentUser(r), form.Method, form.Book)
	if err != nil {
		return web.Fail(err)
	}
	message := "Présence validée, bonne séance !"
	switch {
	case booking.Status == models.Waitlisted:
		message = "Cours complet : tu es sur la liste d'attente, tu pourras pointer si une place se libère"
	case already:
		message = "C'est déjà noté : tu as pointé à " + booking.CheckedInAt.In(support.Location(r)).Format("15h04")
	}
	return web.JSON(map[string]any{"booking": api.BookingOf(booking), "message": message})
}
