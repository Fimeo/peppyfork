package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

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

func TestAPlaceOnAWaitlistCountsInTheQuota(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(1, "week", 0)))
	sub := client.Create(factories.Subscription.For("offer", offer))
	full := client.Create(factories.Class.State(factories.StartingIn(26*time.Hour), factories.Capacity(1)))
	other := client.Create(factories.Class.State(factories.StartingIn(27 * time.Hour)))
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", full.ID), url.Values{"user_id": {fmt.Sprint(client.Create(factories.Subscription).UserID)}})
	member := url.Values{"user_id": {fmt.Sprint(sub.UserID)}}

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", full.ID), member)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": full.ID, "user_id": sub.UserID, "status": models.Waitlisted})

	// Booked on the other class, the member would be promoted past their single weekly session...
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", other.ID), member)
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": other.ID, "user_id": sub.UserID})
}

func TestTheBookingWindowOpensOnTheBoxsDayNotTheServers(t *testing.T) {
	client, _ := newBox(t)
	paris, _ := time.LoadLocation("Europe/Paris")
	publishPlanning(t, client, "booking_window_days = 2, planning_visible_days = 30")
	// Monday 1 March 2027 at 23:30 on the server is already Tuesday 00:30 at the box...
	client.TravelTo(time.Date(2027, 3, 1, 23, 30, 0, 0, time.UTC))
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.StartDate = date.Date{Year: 2027, Month: 1, Day: 1}
	}))
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	thursday := client.Create(factories.Class.State(func(_ *factory.Faker, c *models.Class) {
		c.StartsAt = time.Date(2027, 3, 4, 18, 0, 0, 0, paris)
		c.EndsAt = c.StartsAt.Add(time.Hour)
	}))

	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", thursday.ID), nil)

	client.AssertDatabaseHas("bookings", db.Values{"class_id": thursday.ID, "user_id": member.ID, "status": models.Booked})
}

func TestAWaitlistedMemberWithinTheQuotaIsPromoted(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(1, "week", 1)))
	sub := client.Create(factories.Subscription.For("offer", offer))
	full := client.Create(factories.Class.State(factories.StartingIn(26*time.Hour), factories.Capacity(1)))
	taken := client.Create(factories.Subscription)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", full.ID), url.Values{"user_id": {fmt.Sprint(taken.UserID)}})
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", full.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})

	client.Delete(fmt.Sprintf("/inscriptions/%d", bookingOf(t, client, full.ID, taken.UserID).ID))

	client.AssertDatabaseHas("bookings", db.Values{"class_id": full.ID, "user_id": sub.UserID, "status": models.Booked})
}

func TestALateCancellationCountsInTheQuotaUnlessTheTeamWaivesIt(t *testing.T) {
	client, _ := newBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(1, "week", 0)))
	sub := client.Create(factories.Subscription.For("offer", offer))
	member := url.Values{"user_id": {fmt.Sprint(sub.UserID)}}
	classes := make([]models.Class, 3)
	for i := range classes {
		classes[i] = client.Create(factories.Class.State(factories.StartingIn(time.Duration(2+i) * time.Hour)))
	}

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", classes[0].ID), member)
	client.Delete(fmt.Sprintf("/inscriptions/%d?tardive=0", bookingOf(t, client, classes[0].ID, sub.UserID).ID))
	client.AssertDatabaseHas("bookings", db.Values{"class_id": classes[0].ID, "status": models.Cancelled})

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", classes[1].ID), member)
	client.Delete(fmt.Sprintf("/inscriptions/%d?tardive=1", bookingOf(t, client, classes[1].ID, sub.UserID).ID))
	client.AssertDatabaseHas("bookings", db.Values{"class_id": classes[1].ID, "status": models.LateCancel})

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", classes[2].ID), member).
		AssertFlash("error", "Quota atteint : 1 séance(s) sur 1 cette semaine avec la formule Illimité")
}
