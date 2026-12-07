package memberarchives

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	bookings, subscriptions, err := actions.ArchiveMember(r, member)
	return support.Outcome(r, err, fmt.Sprintf("%s est archivé(e) : %d réservation(s) et %d formule(s) annulée(s)",
		member.Name(), bookings, subscriptions))
}

func Destroy(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &member, db.Values{"status": "active"}), member.Name()+" est de nouveau actif(ve)")
}
