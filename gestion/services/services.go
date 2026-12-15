package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/billing"
	"app/tenancy"
)

type Services struct {
	// Payments is the online payment provider, chosen with PAYMENT_PROVIDER (stripe, or none for
	// the demo mode). Stripe is also chosen when only STRIPE_SECRET_KEY is set... With
	// STRIPE_CONNECT, it is the platform: each box connects its own account, and the app reaches a
	// box's provider through actions.Payments.
	Payments billing.Provider
	// Tenancy says how a request names its box: TENANCY_DOMAIN (lyon.chalk.fr is the box lyon),
	// TENANCY_DEFAULT_BOX (the slug of the box of a host that names none); outside production a
	// request that names no box falls back on the first box.
	Tenancy tenancy.Config
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Payments: paymentProvider(env),
		Tenancy: tenancy.Config{
			Domain:   env.String("TENANCY_DOMAIN", ""),
			Default:  env.String("TENANCY_DEFAULT_BOX", ""),
			Fallback: env.String("APP_ENV", "production") != "production",
		},
	}
}

func paymentProvider(env *config.Env) billing.Provider {
	stripe := billing.Stripe{
		Key:           env.String("STRIPE_SECRET_KEY", ""),
		WebhookSecret: env.String("STRIPE_WEBHOOK_SECRET", ""),
		Currency:      env.String("STRIPE_CURRENCY", "eur"),
		Connect:       env.Bool("STRIPE_CONNECT", false),
	}
	switch env.String("PAYMENT_PROVIDER", "") {
	case "stripe":
		return stripe
	case "none":
		return billing.Offline{}
	}
	if stripe.Enabled() {
		return stripe
	}
	return billing.Offline{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
