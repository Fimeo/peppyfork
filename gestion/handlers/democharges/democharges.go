// Package democharges stands in for the provider's payment page of a single payment, such as a
// class bought online, when no online payment provider is configured.
package democharges

import (
	"fmt"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/billing"
	"app/handlers/demopayments"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	if services.From(r).Payments.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	payment, err := model.Query[models.Payment]().With("user").Find(r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	customer := ""
	if payment.User != nil {
		customer = payment.User.Name()
	}
	return demopayments.Render(r, demopayments.Checkout{
		Customer: customer, Lines: []demopayments.Line{{Label: payment.Label, AmountCents: payment.AmountCents}},
		Total: payment.AmountCents, Paid: payment.Status == "paid",
	})
}

func Store(r *web.Request) *web.Response {
	if services.From(r).Payments.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	payment, err := model.Find[models.Payment](r, routeID(r))
	if err != nil {
		return web.Fail(err)
	}
	ref := fmt.Sprintf("demo_payment_%d", payment.ID)
	event := billing.Event{
		ID: ref, Kind: billing.ChargeSucceeded, Type: "demo.charge", PaymentID: payment.ID,
		Reference: ref, AmountCents: payment.AmountCents,
	}
	if err := actions.HandlePaymentEvent(r, "demo", event); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/paiement-merci")
}

func routeID(r *web.Request) int64 {
	id, _ := r.PathInt("payment")
	return id
}
