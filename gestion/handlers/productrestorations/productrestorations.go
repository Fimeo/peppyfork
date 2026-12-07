// Package productrestorations puts an archived product back in the shop.
package productrestorations

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &p, db.Values{"archived_at": nil, "active": true}), p.Name+" est de nouveau en vente")
}
