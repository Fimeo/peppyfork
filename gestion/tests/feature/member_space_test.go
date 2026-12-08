package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestMembersBookAndCancelTheirOwnClasses(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	client = client.ActingAs(&member)

	client.Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil)
	booking := bookingOf(t, client, class.ID, member.ID)
	if booking.Status != models.Booked {
		t.Fatalf("booking is %q, want booked", booking.Status)
	}

	client.Delete(fmt.Sprintf("/espace/reservations/%d", booking.ID))
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "status": models.Cancelled})
}

func TestMembersCannotBookBeforeTheBookingWindowOpens(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Exec(client.Context(), "update box_settings set booking_window_days = 2"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	class := client.Create(factories.Class.State(factories.StartingIn(10 * 24 * time.Hour)))

	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil)

	client.AssertDatabaseCount("bookings", 0)
}

func TestMembersCannotCancelSomeoneElsesBooking(t *testing.T) {
	client, _ := newBox(t)
	other := client.Create(factories.Subscription)
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), map[string][]string{"user_id": {fmt.Sprint(other.UserID)}})
	booking := bookingOf(t, client, class.ID, other.UserID)
	intruder := client.Create(factories.User)

	client.ActingAs(&intruder).Delete(fmt.Sprintf("/espace/reservations/%d", booking.ID)).AssertNotFound()

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "status": models.Booked})
}

func TestTheOfferDecidesWhetherMembersSeeTheWorkoutAndTheAttendees(t *testing.T) {
	client, _ := newBox(t)
	hidden := client.Create(factories.Offer.State(func(_ *factory.Faker, o *models.Offer) { o.ShowWorkout, o.ShowAttendees = false, false }))
	sub := client.Create(factories.Subscription.For("offer", hidden))
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	class := client.Create(factories.Class.State(factories.StartingIn(2 * time.Hour)))
	workout := models.Workout{Date: dateOf(class.StartsAt), Title: "Fran", Visibility: models.WorkoutMembers}
	if err := model.Create(client.Context(), &workout); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID)).
		AssertOK().AssertInertia("MySpace/Class").AssertProp("workouts", []any{}).AssertProp("attendees", []any{})
}

func TestMembersSeeTheRevealedWorkoutAndWhoComes(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	class := client.Create(factories.Class.State(factories.StartingIn(2 * time.Hour)))
	for _, w := range []models.Workout{
		{Date: dateOf(class.StartsAt), ClassTypeID: &class.ClassTypeID, Title: "Fran", Visibility: models.WorkoutMembers, CoachNotes: "Scaler à 30 kg"},
		{Date: dateOf(class.StartsAt), Title: "Coachs seulement", Visibility: models.WorkoutCoaches},
	} {
		if err := model.Create(client.Context(), &w); err != nil {
			t.Fatal(err)
		}
	}
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), map[string][]string{"user_id": {fmt.Sprint(member.ID)}})

	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID)).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("workouts", 1).Count("attendees", 1).Equals("workouts.0.coach_notes", "")
		})
}
