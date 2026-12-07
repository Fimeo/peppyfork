// Package demopayments stands in for the provider's payment page when no online payment provider
// is configured, so the payment link flow can be tried end to end.
package demopayments

import (
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/billing"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	if services.From(r).Payments.Enabled() {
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
	if services.From(r).Payments.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	sub, err := model.Query[models.Subscription]().With("offer").Find(r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	// One link pays once, however many times the member submits it...
	ref := fmt.Sprintf("demo_%d_%s", sub.ID, r.URL.Query().Get("expires"))
	event := billing.Event{
		ID: ref, Kind: billing.CheckoutCompleted, Type: "demo.checkout", SubscriptionID: sub.ID,
		Reference: ref, AmountCents: sub.PriceCents + registrationFee(sub),
	}
	if err := actions.HandlePaymentEvent(r, "demo", event); err != nil {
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
