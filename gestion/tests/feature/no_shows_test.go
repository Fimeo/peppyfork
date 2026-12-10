package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// wednesday is 3 March 2027 at 20:00 at the box, after the day's 18:00 class.
func wednesday(hour int) time.Time {
	return time.Date(2027, 3, 3, hour, 0, 0, 0, paris())
}

func classStarting(client *laraveltest.Client, at time.Time) models.Class {
	return client.Create(factories.Class.State(func(_ *factory.Faker, c *models.Class) {
		c.StartsAt, c.EndsAt = at, at.Add(time.Hour)
	}))
}

// cardHolder is a member with a card of 10 sessions, limited to one class a week.
func cardHolder(client *laraveltest.Client) models.Subscription {
	offer := client.Create(factories.PackOffer.State(factories.Rules(1, "week", 0)))
	return client.Create(factories.Subscription.For("offer", offer).State(func(_ *factory.Faker, s *models.Subscription) {
		s.SessionsLeft = new(int64(10))
	}))
}

func bookAt(client *laraveltest.Client, class models.Class, userID int64, extra ...string) {
	form := url.Values{"user_id": {fmt.Sprint(userID)}}
	for i := 0; i+1 < len(extra); i += 2 {
		form.Set(extra[i], extra[i+1])
	}
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), form)
}

func markAbsent(t *testing.T, client *laraveltest.Client, class models.Class, userID int64) models.NoShow {
	t.Helper()
	booking := bookingOf(t, client, class.ID, userID)
	client.PatchJSON(fmt.Sprintf("/inscriptions/%d", booking.ID), map[string]any{"attendance": "absent"}).AssertFlash("toast", "Enregistré")
	noShow, err := model.Query[models.NoShow]().WhereEq("booking_id", booking.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return noShow
}

func TestAnAbsenceKeepsTheSessionUsedUntilTheMemberIsMarkedPresent(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(wednesday(20))
	sub := cardHolder(client)
	class := classStarting(client, wednesday(18))
	bookAt(client, class, sub.UserID)
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 9})

	markAbsent(t, client, class, sub.UserID)
	client.AssertDatabaseHas("no_shows", db.Values{"user_id": sub.UserID, "session_used": true, "source": models.NoShowByStaff})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 9})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": sub.UserID, "template_key": "no_show"})

	booking := bookingOf(t, client, class.ID, sub.UserID)
	client.PatchJSON(fmt.Sprintf("/inscriptions/%d", booking.ID), map[string]any{"attendance": "present"})
	client.AssertDatabaseCount("no_shows", 0)
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 9})
}

func TestABoxCanGiveBackTheSessionOfAnAbsence(t *testing.T) {
	client, _ := newBox(t)
	publishPlanning(t, client, "no_show_uses_session = false")
	client.TravelTo(wednesday(20))
	sub := cardHolder(client)
	missed := classStarting(client, wednesday(18))
	thursday := classStarting(client, wednesday(18).AddDate(0, 0, 1))
	bookAt(client, missed, sub.UserID)

	markAbsent(t, client, missed, sub.UserID)
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 10})

	// The absence no longer takes the week's single session...
	bookAt(client, thursday, sub.UserID)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": thursday.ID, "user_id": sub.UserID, "status": models.Booked})

	// Marked present after all, the member used the session...
	client.PatchJSON(fmt.Sprintf("/inscriptions/%d", bookingOf(t, client, missed.ID, sub.UserID).ID), map[string]any{"attendance": "present"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 8})
}

func TestAnAbsenceFeeIsToCollectAndWaivingItCancelsIt(t *testing.T) {
	client, _ := newBox(t)
	publishPlanning(t, client, "no_show_fee_cents = 1000")
	client.TravelTo(wednesday(20))
	sub := cardHolder(client)
	class := classStarting(client, wednesday(18))
	bookAt(client, class, sub.UserID)

	noShow := markAbsent(t, client, class, sub.UserID)
	if noShow.PaymentID == nil {
		t.Fatal("no fee recorded on the absence")
	}
	client.AssertDatabaseHas("payments", db.Values{"id": *noShow.PaymentID, "user_id": sub.UserID, "amount_cents": 1000, "status": "pending"})

	client.Post(fmt.Sprintf("/absences/%d/levee", noShow.ID), url.Values{"reason": {"Malade, a prévenu par téléphone"}}).
		AssertFlash("toast", "Pénalité levée")
	client.AssertDatabaseHas("payments", db.Values{"id": *noShow.PaymentID, "status": "cancelled"})
	client.AssertDatabaseHas("no_shows", db.Values{"id": noShow.ID, "session_used": false, "waive_reason": "Malade, a prévenu par téléphone"})
	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "sessions_left": 10})

	client.Post(fmt.Sprintf("/absences/%d/levee", noShow.ID), nil).AssertFlash("error", "Cette absence est déjà levée")
}

func TestTooManyAbsencesSuspendBookingsUntilOneIsWaived(t *testing.T) {
	client, manager := newBox(t)
	publishPlanning(t, client, "no_show_ban_after = 2, no_show_ban_window_days = 30, no_show_ban_days = 7, planning_visible_days = 30, booking_window_days = 30")
	client.TravelTo(wednesday(20))
	sub := client.Create(factories.Subscription)
	monday, tuesday := classStarting(client, wednesday(18).AddDate(0, 0, -2)), classStarting(client, wednesday(18).AddDate(0, 0, -1))
	later := classStarting(client, wednesday(18).AddDate(0, 0, 2))
	bookAt(client, monday, sub.UserID, "force", "true")
	bookAt(client, tuesday, sub.UserID, "force", "true")

	first := markAbsent(t, client, monday, sub.UserID)
	if first.BannedUntil != nil {
		t.Fatal("a single absence suspended the bookings")
	}
	second := markAbsent(t, client, tuesday, sub.UserID)
	if second.BannedUntil == nil || !second.BannedUntil.Equal(wednesday(20).AddDate(0, 0, 7)) {
		t.Fatalf("bookings suspended until %v, want a week from now", second.BannedUntil)
	}

	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	membership, err := actions.MembershipAt(client.Context(), member.ID, wednesday(20))
	if err != nil {
		t.Fatal(err)
	}
	if membership.NoShows != 2 || membership.BannedUntil == nil {
		t.Fatalf("the member sees %d absences and a suspension until %v", membership.NoShows, membership.BannedUntil)
	}
	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", later.ID), nil).
		AssertFlash("error", "Tes réservations sont suspendues jusqu'au mercredi 10 mars à 20h00, après 2 absences sans prévenir en 30 jours. Passe à l'accueil si c'est une erreur.")
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": later.ID})
	buy(client, member, url.Values{"kind": {"dropin"}, "class_id": {fmt.Sprint(later.ID)}}).
		AssertFlash("error", "Tes réservations sont suspendues jusqu'au mercredi 10 mars à 20h00, après 2 absences sans prévenir en 30 jours. Passe à l'accueil si c'est une erreur.")
	client.AssertDatabaseMissing("payments", db.Values{"class_id": later.ID})

	client.ActingAs(&manager)
	bookAt(client, later, sub.UserID)
	client.AssertDatabaseMissing("bookings", db.Values{"class_id": later.ID})

	client.Post(fmt.Sprintf("/absences/%d/levee", first.ID), nil)
	client.AssertDatabaseHas("no_shows", db.Values{"id": second.ID, "banned_until": nil})
	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", later.ID), nil)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": later.ID, "user_id": member.ID, "status": models.Booked})
}

// requireCheckin asks members to check in every time, so missing it makes them absent...
func requireCheckin(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := db.Table("box_settings").Update(client.Context(), db.Values{"checkin_required": true}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestMembersWhoDidNotCheckInStayUnmarkedUnlessTheBoxRequiresIt(t *testing.T) {
	client, _ := checkinBox(t)
	client.TravelTo(wednesday(20))
	class := classStarting(client, wednesday(18))
	sub := client.Create(factories.Subscription)
	bookAt(client, class, sub.UserID)

	if _, err := actions.MarkMissedClasses(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("bookings", db.Values{"user_id": sub.UserID, "attendance": nil})
	client.AssertDatabaseCount("no_shows", 0)
}

func TestMembersWhoDidNotCheckInAreMarkedAbsentOnce(t *testing.T) {
	client, _ := checkinBox(t)
	requireCheckin(t, client)
	client.TravelTo(wednesday(20))
	class := classStarting(client, wednesday(18))
	missing, came := client.Create(factories.Subscription), client.Create(factories.Subscription)
	bookAt(client, class, missing.UserID)
	bookAt(client, class, came.UserID)
	if _, err := db.Table("bookings").WhereEq("user_id", came.UserID).Update(client.Context(),
		db.Values{"attendance": "present", "checked_in_at": wednesday(18), "checkin_method": actions.CheckinQR}); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := actions.MarkMissedClasses(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("bookings", db.Values{"user_id": missing.UserID, "attendance": "absent"})
	client.AssertDatabaseHas("no_shows", db.Values{"user_id": missing.UserID, "source": models.NoShowByCheckin})
	client.AssertDatabaseCount("no_shows", 1)
	client.AssertDatabaseHas("bookings", db.Values{"user_id": came.UserID, "attendance": "present"})
}

func TestAClassStillRunningIsNotSweptForAbsences(t *testing.T) {
	client, _ := checkinBox(t)
	requireCheckin(t, client)
	client.TravelTo(wednesday(18).Add(30 * time.Minute))
	class := classStarting(client, wednesday(18))
	sub := client.Create(factories.Subscription)
	bookAt(client, class, sub.UserID)

	if _, err := actions.MarkMissedClasses(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("no_shows", 0)
}
