// Package profile is the signed-in member as the API shows them: their account, and what their
// formula allows today.
package profile

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	membership, err := actions.MembershipAt(r, me.ID, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}
	if membership.Subscription != nil {
		membership.Subscription = subscriptionFor(*membership.Subscription)
	}
	return web.JSON(map[string]any{"user": api.ProfileOf(*me), "membership": membership})
}

// subscriptionFor keeps the payment provider's references out of what the member reads.
func subscriptionFor(sub models.Subscription) *models.Subscription {
	sub.ProviderSubRef, sub.CheckoutURL, sub.PaymentProvider = "", "", ""
	return &sub
}
