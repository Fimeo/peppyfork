package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/models"
)

func classForm(class models.Class, startTime string, extra url.Values) url.Values {
	form := url.Values{
		"class_type_id": {fmt.Sprint(class.ClassTypeID)}, "date": {dateOf(class.StartsAt).Format("2006-01-02")},
		"start_time": {startTime}, "duration_min": {"60"}, "capacity": {fmt.Sprint(class.Capacity)},
	}
	for k, v := range extra {
		form[k] = v
	}
	return form
}

func TestMovingAClassEmailsTheBookedAndTheWaitlisted(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	class := client.Create(factories.Class.State(factories.StartingIn(3*24*time.Hour), factories.Capacity(1)))
	booked, waiting := client.Create(factories.Subscription), client.Create(factories.Subscription)
	for _, sub := range []models.Subscription{booked, waiting} {
		client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	}

	client.Put(fmt.Sprintf("/cours/%d", class.ID), classForm(class, "06:30", nil)).
		AssertFlash("toast", "Cours mis à jour : 2 personne(s) prévenue(s) du nouvel horaire")

	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": booked.UserID, "template_key": "class_moved"})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": waiting.UserID, "template_key": "class_moved"})
}

func TestOnlyAMoveEmailsAndTheDeskMayKeepItQuiet(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	class := client.Create(factories.Class.State(factories.StartingIn(3 * 24 * time.Hour)))
	sub := client.Create(factories.Subscription)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	same := class.StartsAt.In(paris()).Format("15:04")

	client.Put(fmt.Sprintf("/cours/%d", class.ID), classForm(class, same, url.Values{"title": {"Team WOD"}}))
	client.Put(fmt.Sprintf("/cours/%d", class.ID), classForm(class, "06:30", url.Values{"notify_members": {"false"}}))

	client.AssertDatabaseMissing("sent_emails", db.Values{"template_key": "class_moved"})
}

func TestMovingASlotEmailsThePeopleBookedOnItsUpcomingClasses(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	slot, classes := thursdaySlot(t, client)
	sub := client.Create(factories.Subscription)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", classes[0].ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})

	client.Put(fmt.Sprintf("/planning/modeles/%d", slot.ID), slotForm(slot, "4", "19:00", "14", true, true))

	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": sub.UserID, "template_key": "class_moved"})
}

func paris() *time.Location {
	loc, _ := time.LoadLocation("Europe/Paris")
	return loc
}
