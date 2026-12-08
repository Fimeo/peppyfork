package feature_test

import (
	"fmt"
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

// typedClass plans a class of the type on the day, at the hour in the box's timezone.
func typedClass(t *testing.T, client *laraveltest.Client, typeID int64, day date.Date, hour int) models.Class {
	t.Helper()
	paris, _ := time.LoadLocation("Europe/Paris")
	start := time.Date(day.Year, day.Month, day.Day, hour, 0, 0, 0, paris)
	class := models.Class{ClassTypeID: typeID, StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 12}
	if err := model.Create(client.Context(), &class); err != nil {
		t.Fatal(err)
	}
	return class
}

func newWorkout(t *testing.T, client *laraveltest.Client, w models.Workout) models.Workout {
	t.Helper()
	if err := model.Create(client.Context(), &w); err != nil {
		t.Fatal(err)
	}
	return w
}

func classWorkoutTitle(t *testing.T, client *laraveltest.Client, classID int64) string {
	t.Helper()
	title := ""
	client.Get(fmt.Sprintf("/cours/%d", classID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("workouts", func(list []any) bool {
			if len(list) == 1 {
				title = list[0].(map[string]any)["title"].(string)
			}
			return len(list) <= 1
		}).Etc()
	})
	return title
}

func TestATypeSessionCoversEveryClassOfItsTypeThatDayAndAClassOwnSessionWins(t *testing.T) {
	client, _ := newBox(t)
	crossfit, hyrox := client.Create(factories.ClassType), client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(2)
	morning, evening := typedClass(t, client, crossfit.ID, day, 7), typedClass(t, client, crossfit.ID, day, 18)
	other := typedClass(t, client, hyrox.ID, day, 12)
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Engine day", Visibility: models.WorkoutCoaches,
		Blocks: db.NewJSON([]models.WorkoutBlock{{Kind: "metcon", Title: "WOD", Content: "400 m run"}})})

	if got := classWorkoutTitle(t, client, morning.ID); got != "Engine day" {
		t.Errorf("morning class shows %q", got)
	}
	if got := classWorkoutTitle(t, client, other.ID); got != "" {
		t.Errorf("the Hyrox class shows %q", got)
	}

	client.Post(fmt.Sprintf("/cours/%d/seance", evening.ID), nil).AssertFlash("toast", "Ce cours a maintenant sa propre séance")
	own, err := model.Query[models.Workout]().WhereEq("class_id", evening.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if own.Title != "Engine day" || own.Visibility != models.WorkoutCoaches || own.Date != day || *own.ClassTypeID != crossfit.ID ||
		len(own.Blocks.V) != 1 || own.Blocks.V[0].Content != "400 m run" {
		t.Errorf("own session not prefilled from its type's: %+v", own)
	}
	client.PutJSON(fmt.Sprintf("/programmation/%d", own.ID), map[string]any{
		"date": day.Format("2006-01-02"), "title": "Prépa Open", "visibility": "coaches",
	}).AssertFlash("toast", "Séance enregistrée")

	if got := classWorkoutTitle(t, client, evening.ID); got != "Prépa Open" {
		t.Errorf("evening class shows %q, want its own session", got)
	}
	if got := classWorkoutTitle(t, client, morning.ID); got != "Engine day" {
		t.Errorf("morning class shows %q, want its type's session", got)
	}
	client.Post(fmt.Sprintf("/cours/%d/seance", evening.ID), nil).AssertFlash("error", "Ce cours a déjà sa propre séance")
	client.AssertDatabaseCount("workouts", 2)
}

func TestTheSessionForEveryClassIsTheLastResort(t *testing.T) {
	client, _ := newBox(t)
	crossfit, hyrox := client.Create(factories.ClassType), client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(2)
	cf, hx := typedClass(t, client, crossfit.ID, day, 7), typedClass(t, client, hyrox.ID, day, 12)
	newWorkout(t, client, models.Workout{Date: day, Title: "Pour tous", Visibility: models.WorkoutCoaches})
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "CrossFit", Visibility: models.WorkoutCoaches})

	if got := classWorkoutTitle(t, client, cf.ID); got != "CrossFit" {
		t.Errorf("CrossFit class shows %q", got)
	}
	if got := classWorkoutTitle(t, client, hx.ID); got != "Pour tous" {
		t.Errorf("Hyrox class shows %q", got)
	}
}

func TestOnlyOneSessionPerDayAndTypeAndPerClass(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(3)
	class := typedClass(t, client, crossfit.ID, day, 18)
	session := func(extra map[string]any) map[string]any {
		body := map[string]any{"date": day.Format("2006-01-02"), "title": "WOD", "visibility": "draft"}
		for k, v := range extra {
			body[k] = v
		}
		return body
	}
	when := actions.FrenchDate(day.In(time.UTC))

	client.PostJSON("/programmation", session(map[string]any{"class_type_id": crossfit.ID}))
	client.PostJSON("/programmation", session(map[string]any{"class_type_id": crossfit.ID})).
		AssertFlash("error", "Le CrossFit du "+when+" est déjà programmé : modifie sa séance plutôt que d'en créer une autre")
	client.PostJSON("/programmation", session(nil))
	client.PostJSON("/programmation", session(nil)).AssertFlash("error", "Une séance pour tous les cours existe déjà le "+when)
	client.PostJSON("/programmation", session(map[string]any{"class_id": class.ID}))
	client.PostJSON("/programmation", session(map[string]any{"class_id": class.ID})).
		AssertFlash("error", "Ce cours a déjà sa propre séance : modifie-la plutôt")
	client.AssertDatabaseCount("workouts", 3)

	// Moving a session onto a day and type already programmed is refused the same way...
	other := newWorkout(t, client, models.Workout{Date: day.AddDays(1), ClassTypeID: &crossfit.ID, Title: "Lendemain", Visibility: models.WorkoutDraft})
	client.PutJSON(fmt.Sprintf("/programmation/%d", other.ID), session(map[string]any{"class_type_id": crossfit.ID})).
		AssertFlash("error", "Le CrossFit du "+when+" est déjà programmé : modifie sa séance plutôt que d'en créer une autre")
	client.AssertDatabaseHas("workouts", db.Values{"id": other.ID, "date": day.AddDays(1)})
}

func TestMembersSeeTheSessionOfTheirOwnClass(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Exec(client.Context(), "update box_settings set wod_reveal = 'immediate'"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(1)
	morning, evening := typedClass(t, client, crossfit.ID, day, 7), typedClass(t, client, crossfit.ID, day, 18)
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Engine day", Visibility: models.WorkoutMembers})
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, ClassID: &evening.ID, Title: "Prépa Open",
		Visibility: models.WorkoutMembers, CoachNotes: "Juges en binôme"})
	member := subscribedMember(t, client)
	for _, c := range []models.Class{morning, evening} {
		if err := model.Create(client.Context(), &models.Booking{ClassID: c.ID, UserID: &member.ID, Status: models.Booked}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", evening.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("workouts", 1).Equals("workouts.0.title", "Prépa Open").Equals("workouts.0.coach_notes", "").Etc()
	})
	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", morning.ID)).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("workouts", 1).Equals("workouts.0.title", "Engine day").Etc()
	})
}

func TestAClassStillPreparingItsOwnSessionShowsNoneToMembers(t *testing.T) {
	client, _ := newBox(t)
	if _, err := db.Exec(client.Context(), "update box_settings set wod_reveal = 'immediate'"); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(1)
	evening := typedClass(t, client, crossfit.ID, day, 18)
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Engine day", Visibility: models.WorkoutMembers})
	newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, ClassID: &evening.ID, Title: "Surprise", Visibility: models.WorkoutDraft})
	member := subscribedMember(t, client)
	if err := model.Create(client.Context(), &models.Booking{ClassID: evening.ID, UserID: &member.ID, Status: models.Booked}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", evening.ID)).AssertOK().AssertProp("workouts", []any{})
}

func TestMembersScoreTheOwnSessionOfTheClassTheyCameTo(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(-1)
	evening := typedClass(t, client, crossfit.ID, day, 18)
	typedClass(t, client, crossfit.ID, day, 7)
	score := models.ScoreTime
	typed := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Engine day", Visibility: models.WorkoutMembers, ScoreType: &score})
	own := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, ClassID: &evening.ID, Title: "Prépa Open",
		Visibility: models.WorkoutMembers, ScoreType: &score})
	member := subscribedMember(t, client)
	if err := model.Create(client.Context(), &models.Booking{ClassID: evening.ID, UserID: &member.ID, Status: models.Booked}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).PostJSON(fmt.Sprintf("/espace/wods/%d/scores", own.ID), map[string]any{"value": 300, "rx": true})
	client.AssertDatabaseHas("performances", db.Values{"user_id": member.ID, "workout_id": own.ID, "value": 300})
	client.ActingAs(&member).PostJSON(fmt.Sprintf("/espace/wods/%d/scores", typed.ID), map[string]any{"value": 280, "rx": true}).AssertNotFound()
	client.AssertDatabaseCount("performances", 1)
}

func TestAWeekCopyTakesOwnSessionsToTheSameClassesAndPublishesThem(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	from := mondayOf(dateOf(time.Now())).AddDays(7)
	to := from.AddDays(7)
	monday, tuesday := typedClass(t, client, crossfit.ID, from, 18), typedClass(t, client, crossfit.ID, from.AddDays(1), 18)
	target := typedClass(t, client, crossfit.ID, to, 18)
	newWorkout(t, client, models.Workout{Date: from, ClassTypeID: &crossfit.ID, Title: "Engine day", Visibility: models.WorkoutMembers})
	newWorkout(t, client, models.Workout{Date: from, ClassTypeID: &crossfit.ID, ClassID: &monday.ID, Title: "Prépa Open", Visibility: models.WorkoutMembers})
	newWorkout(t, client, models.Workout{Date: from.AddDays(1), ClassTypeID: &crossfit.ID, ClassID: &tuesday.ID, Title: "Sans suite", Visibility: models.WorkoutMembers})

	client.PostJSON("/programmation/copies", map[string]any{"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02")}).
		AssertFlash("toast", "2 séance(s) copiée(s) en brouillon")
	client.AssertDatabaseHas("workouts", db.Values{"date": to, "class_type_id": crossfit.ID, "class_id": nil, "title": "Engine day", "visibility": models.WorkoutDraft})
	client.AssertDatabaseHas("workouts", db.Values{"date": to, "class_id": target.ID, "title": "Prépa Open", "visibility": models.WorkoutDraft})
	client.AssertDatabaseMissing("workouts", db.Values{"title": "Sans suite", "date": to.AddDays(1)})

	client.PutJSON("/programmation/semaine/publication", map[string]any{"week": to.Format("2006-01-02"), "visibility": "members"})
	client.AssertDatabaseHas("workouts", db.Values{"class_id": target.ID, "visibility": models.WorkoutMembers})
}

func TestAMovedClassTakesItsOwnSessionAlong(t *testing.T) {
	client, _ := newBox(t)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(3)
	class := typedClass(t, client, crossfit.ID, day, 18)
	own := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, ClassID: &class.ID, Title: "Prépa Open", Visibility: models.WorkoutCoaches})

	client.PutJSON(fmt.Sprintf("/cours/%d", class.ID), map[string]any{
		"class_type_id": crossfit.ID, "date": day.AddDays(1).Format("2006-01-02"), "start_time": "19:00",
		"duration_min": 60, "capacity": 12, "notify_members": false,
	}).AssertFlash("toast", "Cours mis à jour")

	client.AssertDatabaseHas("workouts", db.Values{"id": own.ID, "class_id": class.ID, "date": day.AddDays(1)})
}

func TestCoachesStartTheirOwnClassSessionWithoutReadingAnotherCoachsDraft(t *testing.T) {
	client, manager := newBox(t)
	coach := client.Create(factories.Coach)
	crossfit := client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(3)
	class := typedClass(t, client, crossfit.ID, day, 18)
	draft := newWorkout(t, client, models.Workout{Date: day, ClassTypeID: &crossfit.ID, Title: "Secret", Visibility: models.WorkoutDraft, AuthorID: &manager.ID})

	client.ActingAs(&coach).Post(fmt.Sprintf("/cours/%d/seance", class.ID), nil)
	client.AssertDatabaseHas("workouts", db.Values{"class_id": class.ID, "title": "", "visibility": models.WorkoutDraft, "author_id": coach.ID})

	client.ActingAs(&coach).Get("/programmation/jours/" + day.Format("2006-01-02")).AssertOK().AssertInertia("Programming/Day").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("workouts", 1).Equals("workouts.0.class_id", float64(class.ID)).
				Count("locked", 1).Equals("locked.0.class_type_id", float64(crossfit.ID)).Etc()
		})
	client.ActingAs(&coach).PutJSON(fmt.Sprintf("/programmation/%d", draft.ID), map[string]any{
		"date": day.Format("2006-01-02"), "class_type_id": crossfit.ID, "title": "Changé", "visibility": "members",
	}).AssertNotFound()
}

func TestTheDayEditorListsTheDaysClassesAndAnotherDaysSessions(t *testing.T) {
	client, _ := newBox(t)
	crossfit, hyrox := client.Create(factories.ClassType), client.Create(factories.ClassType)
	day := dateOf(time.Now()).AddDays(3)
	typedClass(t, client, crossfit.ID, day, 7)
	typedClass(t, client, crossfit.ID, day, 18)
	typedClass(t, client, hyrox.ID, day, 12)
	typedClass(t, client, hyrox.ID, day.AddDays(1), 12)
	newWorkout(t, client, models.Workout{Date: day.AddDays(-7), ClassTypeID: &crossfit.ID, Title: "La semaine dernière", Visibility: models.WorkoutCoaches})

	client.Get("/programmation/jours/" + day.Format("2006-01-02")).AssertOK().AssertInertia("Programming/Day").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("classes", 3).Count("workouts", 0).Count("sources", 1).Equals("sources.0.title", "La semaine dernière").Etc()
		})
	client.Get("/programmation/jours/" + day.Format("2006-01-02") + "?depuis=" + day.AddDays(1).Format("2006-01-02")).
		AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Count("sources", 0).Etc() })
}

func mondayOf(d date.Date) date.Date {
	for d.Weekday() != time.Monday {
		d = d.AddDays(-1)
	}
	return d
}
