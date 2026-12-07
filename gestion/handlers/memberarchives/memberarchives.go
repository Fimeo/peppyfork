package memberarchives

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &member, db.Values{"status": "archived"}), member.Name()+" est archivé(e)")
}

func Destroy(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &member, db.Values{"status": "active"}), member.Name()+" est de nouveau actif(ve)")
}
