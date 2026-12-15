package tests

import (
	"context"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/log"

	"app/bootstrap"
	"app/features"
	"app/models"
	"app/tenancy"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, bootstrap.Options(), with...)
	// Tests act for the first box, the one the migrations create, as a request to localhost does.
	ctx, err := tenancy.Named(client.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	box, _ := tenancy.ID(ctx)
	return InBox(client, box)
}

// InBox is client acting for another box: its requests, and the code a test calls with its
// Context, read and write that box's rows.
func InBox(client *laraveltest.Client, box int64) *laraveltest.Client {
	return client.WithContext(func(ctx context.Context) context.Context { return tenancy.With(ctx, box) })
}

// EveryFeature turns every optional feature on for the box, as tests of those features expect...
func EveryFeature(t testing.TB, client *laraveltest.Client) {
	t.Helper()
	box, err := models.Box(client.Context())
	if err == nil {
		err = features.EnableAll(client.Context(), &box)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// NewBrowser is client.NewBrowser acting for the same box.
func NewBrowser(client *laraveltest.Client) *laraveltest.Client {
	box, _ := tenancy.ID(client.Context())
	return InBox(client.NewBrowser(), box)
}

// WithoutBox is the client's context acting for no box, as the console does: it sees every box,
// and may create one.
func WithoutBox(client *laraveltest.Client) context.Context {
	return log.Without(client.Context(), "box")
}
