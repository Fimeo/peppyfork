package checkoutlinks

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	sub, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.CheckoutLink(r, sub, true)
	return support.Outcome(r, err, "Lien de paiement envoyé par e-mail")
}
