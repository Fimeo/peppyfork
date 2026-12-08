package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestCoachesWriteASessionWithBlocksAndAVisibility(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)

	client.ActingAs(&coach).PostJSON("/programmation", map[string]any{
		"date": "2026-12-14", "title": "Engine day", "visibility": "coaches",
		"blocks": []map[string]any{{"kind": "metcon", "title": "WOD", "format": "amrap", "time_cap_min": 20, "content": "400 m run\n15 wall balls"}},
	})

	w, err := model.Query[models.Workout]().WhereEq("title", "Engine day").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if w.Visibility != models.WorkoutCoaches || w.Blocks.V[0].Format != "amrap" || *w.Blocks.V[0].TimeCapMin != 20 {
		t.Errorf("saved %+v", w)
	}
}

func TestCoachesDoNotSeeTheDraftsOfOthers(t *testing.T) {
	client, manager := newBox(t)
	coach := client.Create(factories.Coach)
	monday := date.Of(date.StartOfWeek(time.Now()))
	for _, w := range []models.Workout{
		{Date: monday, Title: "Brouillon", Visibility: models.WorkoutDraft, AuthorID: &manager.ID},
		{Date: monday.AddDays(1), Title: "Prêt", Visibility: models.WorkoutCoaches, AuthorID: &manager.ID},
	} {
		if err := model.Create(client.Context(), &w); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&coach).Get("/programmation?semaine=" + monday.Format("2006-01-02")).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("workouts", 1) })
}

func TestCoachesCannotChangeTheDraftsOfOthers(t *testing.T) {
	client, manager := newBox(t)
	coach := client.Create(factories.Coach)
	draft := models.Workout{Date: date.Of(time.Now()), Title: "Brouillon", Visibility: models.WorkoutDraft, AuthorID: &manager.ID}
	if err := model.Create(client.Context(), &draft); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&coach).PutJSON(fmt.Sprintf("/programmation/%d", draft.ID), map[string]any{
		"date": draft.Date.Format("2006-01-02"), "title": "Publié par un coach", "visibility": "members",
	}).AssertNotFound()

	client.AssertDatabaseHas("workouts", db.Values{"id": draft.ID, "title": "Brouillon", "visibility": models.WorkoutDraft})
}

func TestAWeekIsCopiedAsDraftsAndThenPublished(t *testing.T) {
	client, _ := newBox(t)
	monday := date.Of(date.StartOfWeek(time.Now()))
	w := models.Workout{Date: monday, Title: "Fran", Visibility: models.WorkoutMembers}
	if err := model.Create(client.Context(), &w); err != nil {
		t.Fatal(err)
	}
	next := monday.AddDays(7).Format("2006-01-02")

	client.Post("/programmation/copies", url.Values{"from": {monday.Format("2006-01-02")}, "to": {next}})
	client.AssertDatabaseHas("workouts", db.Values{"date": monday.AddDays(7), "title": "Fran", "visibility": models.WorkoutDraft})

	client.Put("/programmation/semaine/publication", url.Values{"week": {next}, "visibility": {"members"}})
	client.AssertDatabaseHas("workouts", db.Values{"date": monday.AddDays(7), "visibility": models.WorkoutMembers})
}

func TestTheWhiteboardShowsTheDaysSessionsButNotTheDrafts(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(1)
	morning, evening := typedClass(t, client, crossfit.ID, day, 7), typedClass(t, client, crossfit.ID, day, 18)
	fran := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Fran", Visibility: models.WorkoutCoaches})
	newWorkout(t, client, models.Workout{Date: day, Title: "Pas prêt", Visibility: models.WorkoutDraft})
	own := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, ClassID: &evening.ID, Title: "Prépa Open", Visibility: models.WorkoutCoaches})

	client.Get("/programmation/tableau?jour=" + day.Format("2006-01-02")).AssertOK().
		AssertInertia("Programming/Board").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("workouts", 2).Count("classes", 2).
			Equals("classes.0.class_id", float64(morning.ID)).Equals("classes.0.workout_id", float64(fran.ID)).
			Equals("classes.1.workout_id", float64(own.ID)).Etc()
	})
}
