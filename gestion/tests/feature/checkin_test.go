package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// The box sits at Place Bellecour in Lyon...
const boxLat, boxLng = 45.7578, 4.8320

// checkinBox opens self check-in (QR and geolocation, 150 m, from 30 min before to 15 min after
// the start) on Tuesday 2 March 2027 at 18:10 at the box.
func checkinBox(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	client, manager := newBox(t)
	_, err := db.Exec(client.Context(), `update box_settings set timezone = 'Europe/Paris', checkin_enabled = true, checkin_qr = true,
		checkin_geo = true, latitude = $1, longitude = $2, checkin_radius_m = 150, checkin_opens_minutes = 30, checkin_closes_minutes = 15`, boxLat, boxLng)
	if err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(at(18, 10))
	return client, manager
}

func at(hour, minute int) time.Time {
	return time.Date(2027, 3, 2, hour, minute, 0, 0, paris())
}

func classAt(client *laraveltest.Client, hour, minute int, capacity int64) models.Class {
	return client.Create(factories.Class.State(func(_ *factory.Faker, c *models.Class) {
		c.StartsAt = at(hour, minute)
		c.EndsAt, c.Capacity = c.StartsAt.Add(time.Hour), capacity
	}))
}

func memberWith(t *testing.T, client *laraveltest.Client, offer ...models.Offer) models.User {
	t.Helper()
	subscription := factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.StartDate = date.Date{Year: 2027, Month: 1, Day: 1}
	})
	if len(offer) > 0 {
		subscription = subscription.For("offer", offer[0])
	}
	sub := client.Create(subscription)
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func book(t *testing.T, client *laraveltest.Client, class models.Class, member models.User) models.Booking {
	t.Helper()
	booking, err := actions.BookMember(client.Context(), class, member, actions.BookOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	return booking
}

// scan reads the QR code the entrance shows right now, opened by a member of the team...
func scan(t *testing.T, staff *laraveltest.Client) url.Values {
	t.Helper()
	parsed, err := url.Parse(staff.Get("/checkin/affiche").Prop[string]("link"))
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Query()
}

func checkInByQR(client *laraveltest.Client, class models.Class, code url.Values) *webtest.Response {
	return client.Post("/espace/checkin", url.Values{
		"class_id": {fmt.Sprint(class.ID)}, "method": {"qr"}, "expires": code["expires"], "signature": code["signature"],
	})
}

func checkInFrom(client *laraveltest.Client, class models.Class, lat, lng, accuracy float64) *webtest.Response {
	return client.Post("/espace/checkin", url.Values{
		"class_id": {fmt.Sprint(class.ID)}, "method": {"geo"},
		"latitude": {fmt.Sprint(lat)}, "longitude": {fmt.Sprint(lng)}, "accuracy": {fmt.Sprint(accuracy)},
	})
}

func TestAMemberChecksInByScanningTheQRCode(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	booking := book(t, client, class, member)
	code := scan(t, client)
	me := client.ActingAs(&member)

	me.Get("/espace/checkin?"+code.Encode()).AssertOK().AssertInertia("MySpace/Checkin").
		AssertProp("qr_error", "").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("qr.signature", code.Get("signature")).Count("slots", 1).
			Equals("slots.0.checkin_open", true).Equals("slots.0.booking.id", booking.ID)
	})
	checkInByQR(me, class, code).AssertFlash("toast", "Présence validée, bonne séance !")

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "attendance": "present", "checkin_method": "qr", "checked_in_at": at(18, 10)})
}

func TestAnExpiredOrForgedQRCodeIsRefused(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	booking := book(t, client, class, member)
	code := scan(t, client)
	client = client.ActingAs(&member)

	forged := url.Values{"expires": code["expires"], "signature": {"0123456789abcdef"}}
	client.Get("/espace/checkin?"+forged.Encode()).AssertProp("qr", nil).
		AssertProp("qr_error", "Ce QR code n'est pas valable : scanne celui affiché à l'entrée de la box")
	checkInByQR(client, class, forged).AssertFlash("error", "Ce QR code n'est pas valable : scanne celui affiché à l'entrée de la box")

	// A photo of the code taken at 18:10 no longer works once the slot after has passed...
	client.TravelTo(at(18, 21))
	checkInByQR(client, class, code).AssertFlash("error", "Ce QR code a expiré : scanne celui affiché à l'entrée de la box")

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "attendance": nil, "checked_in_at": nil})
}

func TestTheQRCodeOfTheLastSlotStillWorks(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	booking := book(t, client, class, member)
	code := scan(t, client)

	client.TravelTo(at(18, 19))
	checkInByQR(client.ActingAs(&member), class, code).AssertFlash("toast", "Présence validée, bonne séance !")

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "checkin_method": "qr"})
}

func TestAMemberChecksInFromTheirPositionAtTheBox(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	booking := book(t, client, class, member)
	client = client.ActingAs(&member)

	// About 1.1 km away, then a position known to within 900 m only...
	checkInFrom(client, class, boxLat+0.01, boxLng, 20).AssertFlash("error", "Tu sembles être à 1,1 km de la box : le pointage se fait sur place")
	checkInFrom(client, class, boxLat, boxLng, 900).AssertFlash("error", "Position trop imprécise (± 900 m) : active la localisation précise ou scanne le QR code de la box")
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "checked_in_at": nil})

	// About 55 m away...
	checkInFrom(client, class, boxLat+0.0005, boxLng, 30).AssertFlash("toast", "Présence validée, bonne séance !")
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "attendance": "present", "checkin_method": "geo"})
}

func TestCheckInOnlyOpensAroundTheClass(t *testing.T) {
	client, _ := checkinBox(t)
	later := classAt(client, 19, 30, 12)
	earlier := classAt(client, 17, 30, 12)
	member := memberWith(t, client)
	book(t, client, later, member)
	book(t, client, earlier, member)
	client = client.ActingAs(&member)

	checkInFrom(client, later, boxLat, boxLng, 20).AssertFlash("error", "Le pointage de ce cours ouvre à 19h00")
	checkInFrom(client, earlier, boxLat, boxLng, 20).AssertFlash("error", "Le pointage de ce cours est fermé depuis 17h45")
	client.AssertDatabaseMissing("bookings", db.Values{"attendance": "present"})

	client.TravelTo(at(19, 0))
	checkInFrom(client, later, boxLat, boxLng, 20).AssertFlash("toast", "Présence validée, bonne séance !")
	client.AssertDatabaseHas("bookings", db.Values{"class_id": later.ID, "attendance": "present"})
}

func TestAMemberChecksInToTheNextClassWhileTheCurrentOneIsRunning(t *testing.T) {
	client, _ := checkinBox(t)
	current := classAt(client, 17, 30, 12)
	next := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	first := book(t, client, current, member)
	second := book(t, client, next, member)
	client = client.ActingAs(&member)

	client.TravelTo(at(17, 25))
	checkInFrom(client, current, boxLat, boxLng, 20).AssertFlash("toast", "Présence validée, bonne séance !")
	// Still in the first class at 18:05, the member checks in to the one that follows it...
	client.TravelTo(at(18, 5))
	checkInFrom(client, next, boxLat, boxLng, 20).AssertFlash("toast", "Présence validée, bonne séance !")

	client.AssertDatabaseHas("bookings", db.Values{"id": first.ID, "attendance": "present"})
	client.AssertDatabaseHas("bookings", db.Values{"id": second.ID, "attendance": "present", "checked_in_at": at(18, 5)})
}

func TestAMemberBooksAndChecksInFromTheCheckinPage(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	client = client.ActingAs(&member)
	form := url.Values{"class_id": {fmt.Sprint(class.ID)}, "method": {"geo"}, "latitude": {fmt.Sprint(boxLat)},
		"longitude": {fmt.Sprint(boxLng)}, "accuracy": {"20"}}

	client.Post("/espace/checkin", form).AssertFlash("error", "Tu n'es pas inscrit à ce cours")
	client.AssertDatabaseCount("bookings", 0)

	form.Set("book", "true")
	client.Post("/espace/checkin", form).AssertFlash("toast", "Présence validée, bonne séance !")
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "status": models.Booked,
		"attendance": "present", "checkin_method": "geo"})
}

func TestBookingFromTheCheckinPageFollowsTheFormulasRules(t *testing.T) {
	client, _ := checkinBox(t)
	offer := client.Create(factories.Offer.State(factories.Rules(1, "week", 0)))
	member := memberWith(t, client, offer)
	monday := client.Create(factories.Class.State(func(_ *factory.Faker, c *models.Class) {
		c.StartsAt = at(18, 30).AddDate(0, 0, -1)
		c.EndsAt = c.StartsAt.Add(time.Hour)
	}))
	book(t, client, monday, member)
	class := classAt(client, 18, 30, 12)

	client.ActingAs(&member).Post("/espace/checkin", url.Values{"class_id": {fmt.Sprint(class.ID)}, "method": {"geo"}, "book": {"true"},
		"latitude": {fmt.Sprint(boxLat)}, "longitude": {fmt.Sprint(boxLng)}, "accuracy": {"20"}}).
		AssertFlash("error", "Quota atteint : 1 séance(s) sur 1 cette semaine avec la formule Illimité")

	client.AssertDatabaseMissing("bookings", db.Values{"class_id": class.ID})
}

func TestAFullClassPutsTheMemberOnTheWaitlistWithoutCheckingIn(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 1)
	book(t, client, class, memberWith(t, client))
	member := memberWith(t, client)

	client.ActingAs(&member).Post("/espace/checkin", url.Values{"class_id": {fmt.Sprint(class.ID)}, "method": {"geo"}, "book": {"true"},
		"latitude": {fmt.Sprint(boxLat)}, "longitude": {fmt.Sprint(boxLng)}, "accuracy": {"20"}}).
		AssertFlash("toast", "Cours complet : tu es sur la liste d'attente, tu pourras pointer si une place se libère")

	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "status": models.Waitlisted, "checked_in_at": nil})
}

func TestCheckingInTwiceKeepsTheFirstCheckin(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	booking := book(t, client, class, member)
	staff := client
	client = client.ActingAs(&member)

	checkInFrom(client, class, boxLat, boxLng, 20)
	client.TravelTo(at(18, 12))
	checkInByQR(client, class, scan(t, staff)).AssertFlash("toast", "C'est déjà noté : tu as pointé à 18h10")

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "checkin_method": "geo", "checked_in_at": at(18, 10)})
	client.AssertDatabaseCount("bookings", 1)
}

func TestAMemberCannotCheckInSomeoneElse(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	booking := book(t, client, class, memberWith(t, client))
	intruder := client.Create(factories.User)

	checkInByQR(client.ActingAs(&intruder), class, scan(t, client)).AssertFlash("error", "Tu n'es pas inscrit à ce cours")

	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "attendance": nil, "checked_in_at": nil})
	client.AssertDatabaseCount("bookings", 1)
}

func TestACancelledClassCannotBeCheckedInTo(t *testing.T) {
	client, _ := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	book(t, client, class, member)
	if _, err := db.Exec(client.Context(), "update classes set cancelled_at = now() where id = $1", class.ID); err != nil {
		t.Fatal(err)
	}

	checkInFrom(client.ActingAs(&member), class, boxLat, boxLng, 20).AssertFlash("error", "Ce cours est annulé")
}

func TestTheClassPageShowsWhoCheckedInAndHow(t *testing.T) {
	client, manager := checkinBox(t)
	class := classAt(client, 18, 30, 12)
	member := memberWith(t, client)
	book(t, client, class, member)
	other := book(t, client, class, memberWith(t, client))
	checkInByQR(client.ActingAs(&member), class, scan(t, client))

	client = client.ActingAs(&manager)
	client.Patch(fmt.Sprintf("/inscriptions/%d", other.ID), url.Values{"attendance": {"present"}})

	client.Get(fmt.Sprintf("/cours/%d", class.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("bookings.0.checkin_method", "qr").Has("bookings.0.checked_in_at").
			Equals("bookings.1.checkin_method", "desk")
	})
	client.Get("/checkin/affiche").AssertOK().AssertInertia("Checkin/Poster").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("enabled", true).Count("sessions", 1).Equals("sessions.0.checked_in", 2).Equals("sessions.0.booked", 2)
	})
}

func TestCheckinSettingsAreValidated(t *testing.T) {
	client, _ := newBox(t)
	form := settingsForm("CrossFit Test")
	form.Set("checkin_enabled", "1")
	form.Set("checkin_geo", "1")
	form.Set("latitude", "")

	client.Post("/parametres", form).AssertInvalid("latitude", "longitude")

	form.Set("checkin_geo", "0")
	client.Post("/parametres", form).AssertInvalid("checkin_qr")

	form.Set("checkin_qr", "1")
	client.Post("/parametres", form).AssertFlash("toast", "Paramètres de la box enregistrés")
	client.AssertDatabaseHas("box_settings", db.Values{"checkin_qr": true, "checkin_geo": false, "latitude": nil})

	form.Set("checkin_geo", "1")
	form.Set("latitude", "45.7578")
	form.Set("longitude", "4.832")
	form.Set("checkin_radius_m", "5")
	client.Post("/parametres", form).AssertInvalid("checkin_radius_m")

	form.Set("checkin_radius_m", "200")
	client.Post("/parametres", form).AssertFlash("toast", "Paramètres de la box enregistrés")
	client.AssertDatabaseHas("box_settings", db.Values{"checkin_enabled": true, "checkin_geo": true, "checkin_radius_m": 200, "latitude": 45.7578})
}
