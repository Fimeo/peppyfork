package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/paymentwebhooks"
)

// Webhooks are posted by other services, which sign them instead of sending a CSRF token. The
// payment provider posts to /webhooks/{its name}, /webhooks/stripe for Stripe.
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/{provider}", paymentwebhooks.Store)
}
