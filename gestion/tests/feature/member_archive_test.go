package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestArchivingAMemberCancelsTheirBookingsAndFormulas(t *testing.T) {
	client, _ := newBox(t)
	stripe := withStripe(client)
	today := date.Today(client.Context())
	sub := stripeSubscription(client, new(today.AddMonths(6)))
	class := client.Create(factories.Class.State(factories.StartingIn(26*time.Hour), factories.Capacity(1)))
	past := client.Create(factories.Class.State(factories.StartingIn(-26 * time.Hour)))
	waiting := client.Create(factories.Subscription)
	for _, userID := range []int64{sub.UserID, waiting.UserID} {
		client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(userID)}})
	}
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", past.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}, "force": {"true"}})

	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/adherents/%d/archive", sub.UserID), url.Values{}).
		AssertFlash("toast", fmt.Sprintf("%s est archivé(e) : 1 réservation(s) et 1 formule(s) annulée(s)", member.Name()))

	client.AssertDatabaseHas("users", db.Values{"id": sub.UserID, "status": "archived"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Ended, "end_date": today})
	stripe.AssertSent(sentTo("/v1/subscriptions/sub_123", "cancel_at", fmt.Sprint(today.AddDays(1).In(paris()).Unix())))
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": sub.UserID, "status": models.Cancelled})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": past.ID, "user_id": sub.UserID, "status": models.Booked})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": waiting.UserID, "status": models.Booked})
}
