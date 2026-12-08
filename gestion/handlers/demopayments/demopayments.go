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

// Line is one row of what the demo page charges.
type Line struct {
	Label       string `json:"label"`
	AmountCents int64  `json:"amount_cents"`
}

// Checkout is what the demo page shows: who pays, what for, and whether it is paid already.
type Checkout struct {
	Customer  string `json:"customer"`
	Lines     []Line `json:"lines"`
	Total     int64  `json:"total_cents"`
	Recurring bool   `json:"recurring"`
	Paid      bool   `json:"paid"`
}

func Show(r *web.Request) *web.Response {
	if services.From(r).Payments.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	sub, err := model.Query[models.Subscription]().With("offer", "user").Find(r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	lines := []Line{{Label: sub.Offer.Name, AmountCents: sub.PriceCents}}
	if fee := registrationFee(sub); fee > 0 {
		lines = append(lines, Line{Label: "Frais d'inscription", AmountCents: fee})
	}
	if off := discount(sub); off > 0 {
		lines = append(lines, Line{Label: "Code promo", AmountCents: -off})
	}
	return Render(r, Checkout{Customer: sub.User.Name(), Lines: lines, Total: amount(sub),
		Recurring: sub.Offer.IsRecurring(), Paid: sub.Status == models.Active})
}

// Render shows the demo payment page of checkout, posting back to the signed URL it was opened on.
func Render(r *web.Request, checkout Checkout) *web.Response {
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("DemoPayment", inertia.Props{
		"checkout": checkout, "box": map[string]string{"name": box.Name, "logo_url": box.LogoURL()},
		"action": r.URL.RequestURI(),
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
		Reference: ref, AmountCents: amount(sub),
	}
	if err := actions.HandlePaymentEvent(r, "demo", event); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/paiement-merci")
}

func Thanks(r *web.Request) *web.Response {
	return inertia.Render("DemoPayment", inertia.Props{"done": true, "cancelled": r.URL.Query().Get("annule") != ""})
}

// amount is what the payment page charges today: the price, plus the fee and less the promo code
// of a first payment...
func amount(sub models.Subscription) int64 {
	return sub.PriceCents + registrationFee(sub) - discount(sub)
}

func registrationFee(sub models.Subscription) int64 {
	if sub.Status == models.Pending {
		return sub.RegistrationFee
	}
	return 0
}

func discount(sub models.Subscription) int64 {
	if sub.Status == models.Pending {
		return sub.DiscountCents
	}
	return 0
}

func routeID(r *web.Request) int64 {
	id, _ := r.PathInt("subscription")
	return id
}
