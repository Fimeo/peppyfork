package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/billing"
)

type Services struct {
	Stripe billing.Stripe
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Stripe: billing.Stripe{
			Key:           env.String("STRIPE_SECRET_KEY", ""),
			WebhookSecret: env.String("STRIPE_WEBHOOK_SECRET", ""),
			Currency:      env.String("STRIPE_CURRENCY", "eur"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
