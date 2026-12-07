package salecancellations

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	sale, err := model.FromRoute[models.Sale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.CancelSale(r, sale), "Vente annulée, articles remis en stock")
}
