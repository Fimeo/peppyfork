// Package offerversions changes a formula for new members only: the new version is offered from
// now on, and the members already on the formula keep the old one, its price and its rules.
package offerversions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/offers"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	old, err := model.FromRoute[models.Offer](r, "offer")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[offers.Form]()
	if err != nil {
		return web.Fail(err)
	}
	if old.ReplacedByID != nil {
		return support.Refuse(r, "Cette formule a déjà été remplacée : modifie sa dernière version")
	}
	version := form.Offer()
	version.Active = true
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &version); err != nil {
			return err
		}
		return model.Update(ctx, &old, db.Values{"active": false, "replaced_by_id": version.ID})
	})
	return support.Outcome(r, err, fmt.Sprintf("Nouvelle version de %s proposée aux nouveaux adhérents : les abonnés actuels gardent l'ancienne", old.Name))
}
