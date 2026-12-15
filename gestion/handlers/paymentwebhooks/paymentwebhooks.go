// Package paymentwebhooks receives the notifications of the payment provider, at
// /webhooks/{provider}, and hands them to the app in its own terms... A platform's notification
// names the box's account; otherwise the box is the one of the address it was posted to.
package paymentwebhooks

import (
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	provider := services.From(r).Payments
	if !provider.Enabled() || r.PathValue("provider") != provider.Name() {
		return web.Abort(http.StatusNotFound)
	}
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		slog.WarnContext(r, "Payment webhook body could not be read.", "provider", provider.Name(), "error", err)
		return web.Abort(http.StatusBadRequest)
	}
	event, err := provider.ParseWebhook(payload, r.Header, date.Now(r))
	if err != nil {
		slog.WarnContext(r, "Payment webhook rejected.", "provider", provider.Name(), "error", err)
		return web.Abort(http.StatusBadRequest)
	}
	ctx, found, err := actions.PaymentEventBox(r, event)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		slog.InfoContext(r, "Payment event ignored: no box.", "provider", provider.Name(), "event_id", event.ID, "event_type", event.Type)
		return web.JSON(map[string]bool{"received": true})
	}
	if err := actions.HandlePaymentEvent(ctx, provider.Name(), event); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(ctx, "Payment event handled.", "provider", provider.Name(), "event_id", event.ID,
		"event_type", event.Type, "kind", event.Kind)
	return web.JSON(map[string]bool{"received": true})
}
