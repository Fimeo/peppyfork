package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func TestTheMonthlyQuotaOfAnOfferIsEnforced(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(1, "month", 0)))
	sub := client.Create(factories.Subscription.For("offer", offer))
	first := client.Create(factories.Class.State(factories.StartingIn(26 * time.Hour)))
	second := client.Create(factories.Class.State(factories.StartingIn(50 * time.Hour)))
	member := url.Values{"user_id": {fmt.Sprint(sub.UserID)}}

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", first.ID), member)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", second.ID), member)

	client.AssertDatabaseHas("bookings", db.Values{"class_id": first.ID, "user_id": sub.UserID})
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": second.ID, "user_id": sub.UserID})

	member.Set("force", "true")
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", second.ID), member)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": second.ID, "user_id": sub.UserID, "forced": true})
}

func TestAnOfferLimitsTheBookingsAhead(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(10, "week", 1)))
	sub := client.Create(factories.Subscription.For("offer", offer))
	first := client.Create(factories.Class.State(factories.StartingIn(3 * time.Hour)))
	second := client.Create(factories.Class.State(factories.StartingIn(5 * time.Hour)))
	member := url.Values{"user_id": {fmt.Sprint(sub.UserID)}}

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", first.ID), member)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", second.ID), member)

	client.AssertDatabaseCount("bookings", 1)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": first.ID, "status": models.Booked})
}
