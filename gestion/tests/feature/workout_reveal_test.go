package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestAClassTypeCanRevealItsSessionOnlyOnceItsClassesAreOver(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Exec(client.Context(), "update box_settings set wod_reveal = 'same_day'"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	crossfit, hyrox := client.Create(factories.ClassType), client.Create(factories.ClassType)
	client.PutJSON(fmt.Sprintf("/types-cours/%d", crossfit.ID), map[string]any{
		"name": crossfit.Name, "color": "#123456", "default_capacity": 12, "default_duration_min": 60, "wod_reveal": "after_class",
	}).AssertFlash("toast", "Type de cours modifié")
	client.AssertDatabaseHas("class_types", db.Values{"id": crossfit.ID, "wod_reveal": "after_class"})

	day := dateOf(time.Now()).AddDays(1)
	morning, evening := typedClass(t, client, crossfit.ID, day, 7), typedClass(t, client, crossfit.ID, day, 18)
	open := typedClass(t, client, hyrox.ID, day, 12)
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Fran", Focus: "Jambes / tirage",
		Visibility: models.WorkoutMembers})
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &hyrox.ID, Title: "Hyrox sim", Visibility: models.WorkoutMembers})
	member := subscribedMember(t, client)
	for _, c := range []models.Class{morning, evening} {
		if err := model.Create(client.Context(), &models.Booking{ClassID: c.ID, UserID: &member.ID, Status: models.Booked}); err != nil {
			t.Fatal(err)
		}
	}
	asMember := client.ActingAs(&member)

	// At noon the morning class is over, but the evening one still follows the same session.
	asMember.TravelTo(day.In(paris()).Add(12 * time.Hour))
	asMember.Get(fmt.Sprintf("/espace/cours/%d", evening.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("workouts", 0).Equals("focus", "Jambes / tirage").Etc()
	})
	asMember.Get(fmt.Sprintf("/espace/cours/%d", morning.ID)).AssertOK().AssertProp("workouts", []any{})
	asMember.Get(fmt.Sprintf("/espace/cours/%d", open.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("workouts.0.title", "Hyrox sim").Etc()
	})
	asMember.Get("/espace?semaine=" + day.String()).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals(fmt.Sprintf("focus.%d", evening.ID), "Jambes / tirage").Etc()
	})

	asMember.TravelTo(day.In(paris()).Add(19*time.Hour + 5*time.Minute))
	asMember.Get(fmt.Sprintf("/espace/cours/%d", evening.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("workouts.0.title", "Fran").Etc()
	})
}
