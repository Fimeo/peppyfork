package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// newBox starts an application with a configured box and signs in its manager.
func newBox(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, models.User) {
	t.Helper()
	client := tests.New(t, with...)
	box := models.BoxSettings{Name: "CrossFit Test", City: "Lyon", WaitlistEnabled: true}
	if err := model.Create(tests.WithoutBox(client), &box); err != nil {
		t.Fatal(err)
	}
	tests.EveryFeature(t, client)
	manager := client.Create(factories.Manager)
	return client.ActingAs(&manager), manager
}

func bookingOf(t *testing.T, client *laraveltest.Client, classID, userID int64) models.Booking {
	t.Helper()
	booking, err := model.Query[models.Booking]().WhereEq("class_id", classID).WhereEq("user_id", userID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return booking
}

// dateOf is the box's calendar day of an instant...
func dateOf(t time.Time) date.Date {
	paris, _ := time.LoadLocation("Europe/Paris")
	return date.Of(t.In(paris))
}
