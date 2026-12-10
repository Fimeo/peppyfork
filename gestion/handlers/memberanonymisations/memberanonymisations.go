// Package memberanonymisations erases an archived member's personal data, for the managers.
package memberanonymisations

import (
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
	return support.Outcome(r, actions.AnonymiseMember(r, member), "Données personnelles effacées : il reste les factures et l'historique des paiements, sans nom ni coordonnées")
}
