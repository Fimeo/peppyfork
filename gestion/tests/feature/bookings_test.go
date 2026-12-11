package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestStaffBooksAMemberWithASubscription(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	class := client.Create(factories.Class)

	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})

	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": sub.UserID, "status": models.Booked, "subscription_id": sub.ID})
}

func TestAMemberWithoutSubscriptionNeedsAForcedBooking(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	class := client.Create(factories.Class)
	path := fmt.Sprintf("/cours/%d/inscriptions", class.ID)

	client.Post(path, url.Values{"user_id": {fmt.Sprint(member.ID)}})
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": class.ID, "user_id": member.ID})

	client.Post(path, url.Values{"user_id": {fmt.Sprint(member.ID)}, "force": {"true"}})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "status": models.Booked, "forced": true})
}

func TestAFullClassPutsMembersOnTheWaitlistAndForcingLetsThemIn(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.Capacity(1)))
	first := client.Create(factories.Subscription)
	second := client.Create(factories.Subscription)
	path := fmt.Sprintf("/cours/%d/inscriptions", class.ID)

	client.Post(path, url.Values{"user_id": {fmt.Sprint(first.UserID)}})
	client.Post(path, url.Values{"user_id": {fmt.Sprint(second.UserID)}})
	if got := bookingOf(t, client, class.ID, second.UserID); got.Status != models.Waitlisted {
		t.Fatalf("second member is %q, want waitlisted", got.Status)
	}

	client.Post(path, url.Values{"user_id": {fmt.Sprint(second.UserID)}, "force": {"true"}})
	if got := bookingOf(t, client, class.ID, second.UserID); got.Status != models.Booked {
		t.Fatalf("forced member is %q, want booked", got.Status)
	}
	client.AssertDatabaseCount("bookings", 2)
}

func TestCancellingABookingPromotesTheWaitlist(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.Capacity(1)))
	first := client.Create(factories.Subscription)
	second := client.Create(factories.Subscription)
	path := fmt.Sprintf("/cours/%d/inscriptions", class.ID)
	client.Post(path, url.Values{"user_id": {fmt.Sprint(first.UserID)}})
	client.Post(path, url.Values{"user_id": {fmt.Sprint(second.UserID)}})

	booking := bookingOf(t, client, class.ID, first.UserID)
	client.Delete(fmt.Sprintf("/inscriptions/%d", booking.ID))

	if got := bookingOf(t, client, class.ID, first.UserID); got.Status != models.Cancelled {
		t.Errorf("cancelled booking is %q", got.Status)
	}
	if got := bookingOf(t, client, class.ID, second.UserID); got.Status != models.Booked {
		t.Errorf("waitlisted member is %q, want booked", got.Status)
	}
}

func TestManagersChangeTheCapacityOfAClass(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class)

	client.Put(fmt.Sprintf("/cours/%d", class.ID), url.Values{
		"capacity": {"20"}, "date": {class.StartsAt.Format("2006-01-02")}, "start_time": {"18:00"}, "duration_min": {"60"},
		"class_type_id": {fmt.Sprint(class.ClassTypeID)},
	})

	client.AssertDatabaseHas("classes", db.Values{"id": class.ID, "capacity": 20})
}

func sessionsLeft(n int64) func(*factory.Faker, *models.Subscription) {
	return func(_ *factory.Faker, s *models.Subscription) { s.SessionsLeft = &n }
}

func TestCancellingAClassGivesTheSessionsBack(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	class := client.Create(factories.Class.State(factories.Capacity(1)))
	booked := client.Create(factories.Subscription.State(sessionsLeft(5)))
	waiting := client.Create(factories.Subscription.State(sessionsLeft(5)))
	for _, sub := range []models.Subscription{booked, waiting} {
		client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	}
	client.AssertDatabaseHas("subscriptions", db.Values{"id": booked.ID, "sessions_left": 4})

	client.Post(fmt.Sprintf("/cours/%d/annulation", class.ID), url.Values{"reason": {"Coach malade"}})

	client.AssertDatabaseHas("subscriptions", db.Values{"id": booked.ID, "sessions_left": 5})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": waiting.ID, "sessions_left": 5})
	client.AssertDatabaseHas("bookings", db.Values{"user_id": waiting.UserID, "status": models.Cancelled, "waitlist_position": nil})
}

func TestCancellingTheSameBookingTwiceGivesTheSessionBackOnce(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class)
	sub := client.Create(factories.Subscription.State(sessionsLeft(5)))
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	// Both requests of a double click read the booking before either cancels it...
	stale := bookingOf(t, client, class.ID, sub.UserID)

	for range 2 {
		if err := actions.CancelBooking(client.Context(), stale, false, false); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 5})
}

func TestTheWaitlistSkipsAMemberWhoseFormulaNoLongerCoversTheClass(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.Capacity(1)))
	first := client.Create(factories.Subscription)
	lapsed := client.Create(factories.Subscription.State(sessionsLeft(1)))
	next := client.Create(factories.Subscription)
	path := fmt.Sprintf("/cours/%d/inscriptions", class.ID)
	for _, sub := range []models.Subscription{first, lapsed, next} {
		client.Post(path, url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	}
	if _, err := db.Exec(client.Context(), "update subscriptions set sessions_left = 0 where id = $1", lapsed.ID); err != nil {
		t.Fatal(err)
	}

	client.Delete(fmt.Sprintf("/inscriptions/%d", bookingOf(t, client, class.ID, first.UserID).ID))

	if got := bookingOf(t, client, class.ID, lapsed.UserID); got.Status != models.Waitlisted {
		t.Errorf("member without sessions left is %q, want still waitlisted", got.Status)
	}
	if got := bookingOf(t, client, class.ID, next.UserID); got.Status != models.Booked {
		t.Errorf("next eligible member is %q, want booked", got.Status)
	}
	client.AssertDatabaseHas("subscriptions", db.Values{"id": lapsed.ID, "sessions_left": 0})
}

func TestBookingAgainAfterCancellingInTimeKeepsOneRow(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	class := client.Create(factories.Class.State(factories.StartingIn(48 * time.Hour)))
	client = client.ActingAs(&member)

	client.Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil)
	booking := bookingOf(t, client, class.ID, member.ID)
	client.Delete(fmt.Sprintf("/espace/reservations/%d", booking.ID))
	client.Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil)

	client.AssertDatabaseCount("bookings", 1)
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "status": models.Booked, "cancelled_at": nil})
}
