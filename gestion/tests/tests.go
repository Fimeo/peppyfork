package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/features"
	"app/models"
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

	return laraveltest.New(t, bootstrap.Options(), with...)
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
