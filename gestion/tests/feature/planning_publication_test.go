package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// thursdaySlot is a Thursday 18:00 slot with its classes generated for the two weeks after this one...
func thursdaySlot(t *testing.T, client *laraveltest.Client) (models.ScheduleTemplate, []models.Class) {
	t.Helper()
	classType := client.Create(factories.ClassType)
	slot := models.ScheduleTemplate{ClassTypeID: classType.ID, Weekday: 4, StartTime: "18:00", DurationMin: 60, Capacity: 14, Active: true}
	if err := model.Create(client.Context(), &slot); err != nil {
		t.Fatal(err)
	}
	monday := date.Of(date.StartOfWeek(time.Now())).AddDays(7)
	if _, err := actions.GenerateClasses(client.Context(), monday, 2); err != nil {
		t.Fatal(err)
	}
	classes, err := model.Query[models.Class]().WhereEq("template_id", slot.ID).OrderBy("starts_at").Get(client.Context())
	if err != nil || len(classes) != 2 {
		t.Fatalf("generated %d classes (%v), want 2", len(classes), err)
	}
	return slot, classes
}

func slotForm(slot models.ScheduleTemplate, weekday, start, capacity string, active, apply bool) url.Values {
	return url.Values{
		"class_type_id": {fmt.Sprint(slot.ClassTypeID)}, "weekday": {weekday}, "start_time": {start},
		"duration_min": {"60"}, "capacity": {capacity}, "active": {fmt.Sprint(active)}, "apply_to_upcoming": {fmt.Sprint(apply)},
	}
}

func TestASlotChangeCanFollowIntoItsUpcomingClassesExceptThoseChangedByHand(t *testing.T) {
	client, _ := newBox(t)
	slot, classes := thursdaySlot(t, client)
	first, second := classes[0], classes[1]
	client.Put(fmt.Sprintf("/cours/%d", first.ID), url.Values{
		"class_type_id": {fmt.Sprint(slot.ClassTypeID)}, "date": {dateOf(first.StartsAt).Format("2006-01-02")},
		"start_time": {"18:00"}, "duration_min": {"60"}, "capacity": {"20"},
	})

	client.Put(fmt.Sprintf("/planning/modeles/%d", slot.ID), slotForm(slot, "5", "07:00", "10", true, true))

	client.AssertDatabaseHas("classes", db.Values{"id": first.ID, "capacity": 20, "customized": true, "starts_at": first.StartsAt})
	paris, _ := time.LoadLocation("Europe/Paris")
	friday := second.TemplateDay.AddDays(1)
	at := friday.In(paris).Add(7 * time.Hour)
	client.AssertDatabaseHas("classes", db.Values{"id": second.ID, "capacity": 10, "starts_at": at, "template_day": friday})

	if _, err := actions.GenerateClasses(client.Context(), dateOf(first.StartsAt), 2); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("classes", 2)
}

func TestASlotChangeLeavesGeneratedClassesAloneUnlessAsked(t *testing.T) {
	client, _ := newBox(t)
	slot, classes := thursdaySlot(t, client)

	client.Put(fmt.Sprintf("/planning/modeles/%d", slot.ID), slotForm(slot, "4", "18:00", "30", true, false))

	client.AssertDatabaseHas("classes", db.Values{"id": classes[0].ID, "capacity": 14})
	client.AssertDatabaseHas("schedule_templates", db.Values{"id": slot.ID, "capacity": 30})
}

func TestRemovingASlotRemovesItsUpcomingClassesNobodyBooked(t *testing.T) {
	client, _ := newBox(t)
	slot, classes := thursdaySlot(t, client)
	sub := client.Create(factories.Subscription)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", classes[1].ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})

	client.DeleteJSON(fmt.Sprintf("/planning/modeles/%d", slot.ID), map[string]any{"apply_to_upcoming": true})

	client.AssertDatabaseMissing("classes", db.Values{"id": classes[0].ID})
	client.AssertDatabaseHas("classes", db.Values{"id": classes[1].ID})
	client.AssertDatabaseMissing("schedule_templates", db.Values{"id": slot.ID})
}

func TestAnInactiveSlotCanBeCreated(t *testing.T) {
	client, _ := newBox(t)
	classType := client.Create(factories.ClassType)

	client.Post("/planning/modeles", slotForm(models.ScheduleTemplate{ClassTypeID: classType.ID}, "2", "07:00", "12", false, true))

	client.AssertDatabaseHas("schedule_templates", db.Values{"weekday": 2, "active": false})
	client.AssertDatabaseCount("classes", 0)
}

func publishPlanning(t *testing.T, client *laraveltest.Client, values string) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "update box_settings set "+values); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestMembersOnlySeeAndBookThePublishedPlanning(t *testing.T) {
	client, _ := newBox(t)
	publishPlanning(t, client, "planning_visible_days = 3, booking_window_days = 30")
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	soon := client.Create(factories.Class.State(factories.StartingIn(26 * time.Hour)))
	later := client.Create(factories.Class.State(factories.StartingIn(10 * 24 * time.Hour)))
	client = client.ActingAs(&member)

	for _, c := range []models.Class{soon, later} {
		client.Get("/espace?semaine=" + dateOf(c.StartsAt).Format("2006-01-02")).AssertOK().
			AssertInertiaMatches(func(props *webtest.JSON) {
				want := 0
				if c.ID == soon.ID {
					want = 1
				}
				props.Count("classes", want)
			})
	}
	client.Get(fmt.Sprintf("/espace/cours/%d", later.ID)).AssertNotFound()
	client.Post(fmt.Sprintf("/espace/cours/%d/reservations", later.ID), nil)

	client.AssertDatabaseCount("bookings", 0)
}

func TestAWeeklyPublicationOpensTheNextWeekAtItsTime(t *testing.T) {
	paris, _ := time.LoadLocation("Europe/Paris")
	box := models.BoxSettings{Timezone: "Europe/Paris", PlanningPublication: "weekly", PlanningPublishWeekday: 7, PlanningPublishTime: "18:00"}
	// Sunday 13 December 2026...
	before := time.Date(2026, 12, 13, 17, 59, 0, 0, paris)
	after := time.Date(2026, 12, 13, 18, 0, 0, 0, paris)

	if got, want := box.PlanningVisibleUntil(before), time.Date(2026, 12, 14, 0, 0, 0, 0, paris); !got.Equal(want) {
		t.Fatalf("before publication visible until %v, want %v", got, want)
	}
	if got, want := box.PlanningVisibleUntil(after), time.Date(2026, 12, 21, 0, 0, 0, 0, paris); !got.Equal(want) {
		t.Fatalf("after publication visible until %v, want %v", got, want)
	}
	if next := box.NextPlanningPublication(after); !next.Equal(time.Date(2026, 12, 20, 18, 0, 0, 0, paris)) {
		t.Fatalf("next publication %v", next)
	}
}
