// Package paymentwebhooks receives the notifications of the payment provider, at
// /webhooks/{provider}, and hands them to the app in its own terms...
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
	if err := actions.HandlePaymentEvent(r, provider.Name(), event); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "Payment event handled.", "provider", provider.Name(), "event_id", event.ID,
		"event_type", event.Type, "kind", event.Kind)
	return web.JSON(map[string]bool{"received": true})
}
