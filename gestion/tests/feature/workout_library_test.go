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

func TestTheProgrammingDayOffersTheBenchmarkLibrary(t *testing.T) {
	client, _ := newBox(t)

	client.Get("/programmation/jours/" + dateOf(time.Now()).String()).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("library", 20)
		})
	client.AssertDatabaseHas("workout_templates", db.Values{"name": "Fran", "category": "girls", "score_type": models.ScoreTime})
	client.AssertDatabaseHas("workout_templates", db.Values{"name": "CrossFit Total", "category": "strength", "score_type": models.ScoreLoad})
	client.AssertDatabaseHas("exercises", db.Values{"name": "Murph", "category": "benchmark"})
}

func TestCoachesKeepSessionsInTheLibraryAndOnlyRemoveTheirOwn(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)
	other := client.Create(factories.Coach)
	session := map[string]any{"name": "Prépa Open", "category": "box", "focus": "Engine",
		"blocks": []map[string]any{{"kind": "metcon", "title": "WOD", "content": "AMRAP 20 : 10 burpees"}}}

	client.ActingAs(&coach).PostJSON("/programmation/bibliotheque", session).AssertFlash("toast", "« Prépa Open » est dans la bibliothèque")
	kept, err := model.Query[models.WorkoutTemplate]().Where("name", "=", "Prépa Open").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/programmation/bibliotheque/%d", kept.ID)

	client.ActingAs(&other).Delete(path).
		AssertFlash("error", "Seuls les gérants peuvent retirer de la bibliothèque une séance qu'un autre a ajoutée")
	client.AssertDatabaseHas("workout_templates", db.Values{"id": kept.ID, "author_id": coach.ID})
	client.ActingAs(&coach).Delete(path).AssertFlash("toast", "Séance retirée de la bibliothèque")
	client.AssertDatabaseMissing("workout_templates", db.Values{"id": kept.ID})
}

func TestAScoreOnABenchmarkSessionCountsAsARecordOfTheBenchmark(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(-1)
	class := typedClass(t, client, crossfit.ID, day, 18)
	fran := models.Exercise{Name: "Fran", Category: "benchmark", ScoreType: models.ScoreTime}
	if err := model.Create(client.Context(), &fran); err != nil {
		t.Fatal(err)
	}
	score := models.ScoreTime
	w := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Fran", Visibility: models.WorkoutMembers,
		ScoreType: &score, ExerciseID: &fran.ID})
	member := subscribedMember(t, client)
	if err := model.Create(client.Context(), &models.Booking{ClassID: class.ID, UserID: &member.ID, Status: models.Booked}); err != nil {
		t.Fatal(err)
	}

	before := models.Performance{UserID: member.ID, ExerciseID: &fran.ID, Date: day.AddDays(-30), ScoreType: models.ScoreTime, Value: 300}
	if err := model.Create(client.Context(), &before); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).PostJSON(fmt.Sprintf("/espace/wods/%d/scores", w.ID), map[string]any{"value": 245, "rx": true}).
		AssertFlash("toast", "Nouveau record perso sur Fran, bravo !")
	client.AssertDatabaseHas("performances", db.Values{"user_id": member.ID, "workout_id": w.ID, "exercise_id": fran.ID, "value": 245})
}
