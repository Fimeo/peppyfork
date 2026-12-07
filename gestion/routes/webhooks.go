package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/stripewebhooks"
)

// Webhooks are posted by other services, which sign them instead of sending a CSRF token.
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/stripe", stripewebhooks.Store)
}
