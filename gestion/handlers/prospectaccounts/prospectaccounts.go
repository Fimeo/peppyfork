// Package prospectaccounts opens a prospect's member account, so the desk can give them a formula.
package prospectaccounts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	SendWelcome bool `json:"send_welcome"`
}

func Store(r *web.Request) *web.Response {
	prospect, err := model.FromRoute[models.Prospect](r, "prospect")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if prospect.UserID != nil {
		return web.Redirect(fmt.Sprintf("/adherents/%d", *prospect.UserID))
	}
	if prospect.Email == "" {
		return support.Refuse(r, "Ajoute l'e-mail du prospect pour lui ouvrir un compte")
	}
	var member models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		member, err = model.Query[models.User]().WhereEq("email", prospect.Email).First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			member, err = actions.CreateAccount(ctx, models.User{FirstName: prospect.FirstName, LastName: prospect.LastName,
				Email: prospect.Email, Phone: prospect.Phone, Source: "Prospect"}, form.SendWelcome)
		}
		if err != nil {
			return err
		}
		return model.Update(ctx, &prospect, db.Values{"user_id": member.ID})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Compte prêt : ajoute-lui une formule pour le convertir")
	return web.Redirect(fmt.Sprintf("/adherents/%d", member.ID))
}
