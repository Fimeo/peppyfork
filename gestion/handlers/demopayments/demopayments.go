// Package demopayments stands in for Stripe Checkout when no Stripe key is configured, so the
// payment link flow can be tried end to end.
package demopayments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	if services.From(r).Stripe.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	sub, err := model.Query[models.Subscription]().With("offer", "user").Find(r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("DemoPayment", inertia.Props{
		"subscription": sub, "box": map[string]string{"name": box.Name, "logo_url": box.LogoURL()},
		"fee": registrationFee(sub), "action": r.URL.RequestURI(),
	})
}

func Store(r *web.Request) *web.Response {
	if services.From(r).Stripe.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	sub, err := model.Query[models.Subscription]().With("offer").Find(r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	object, _ := json.Marshal(map[string]any{
		"id": fmt.Sprintf("cs_demo_%d_%d", sub.ID, sub.UpdatedAt.Unix()), "amount_total": sub.PriceCents + registrationFee(sub),
		"metadata": map[string]string{"subscription_id": strconv.FormatInt(sub.ID, 10)},
	})
	var event actions.StripeEvent
	event.Type = "checkout.session.completed"
	event.Data.Object = object
	if err := actions.HandleStripeEvent(r, event); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/paiement-merci")
}

func Thanks(r *web.Request) *web.Response {
	return inertia.Render("DemoPayment", inertia.Props{"done": true})
}

func registrationFee(sub models.Subscription) int64 {
	if sub.Status == models.Pending && sub.Offer != nil {
		return sub.Offer.RegistrationFeeCents
	}
	return 0
}

func routeID(r *web.Request) int64 {
	id, _ := r.PathInt("subscription")
	return id
}
