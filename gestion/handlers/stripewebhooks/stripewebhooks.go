package stripewebhooks

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		slog.WarnContext(r, "Stripe webhook body could not be read.", "error", err)
		return web.Abort(http.StatusBadRequest)
	}
	if err := services.From(r).Stripe.VerifyWebhook(payload, r.Header.Get("Stripe-Signature"), date.Now(r)); err != nil {
		slog.WarnContext(r, "Stripe webhook signature rejected.", "error", err)
		return web.Abort(http.StatusBadRequest)
	}
	var event actions.StripeEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		slog.WarnContext(r, "Stripe webhook payload is not valid JSON.", "error", err)
		return web.Abort(http.StatusBadRequest)
	}
	if err := actions.HandleStripeEvent(r, event); err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "Stripe event handled.", "event_id", event.ID, "event_type", event.Type)
	return web.JSON(map[string]bool{"received": true})
}
