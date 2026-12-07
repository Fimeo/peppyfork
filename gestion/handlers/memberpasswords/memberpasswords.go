package memberpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	member, err := model.FromRoute[models.User](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageStaff(&member)); err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.ResetPassword(r, member), "Nouveau mot de passe envoyé à "+member.Email+", ses sessions ouvertes sont déconnectées")
}
