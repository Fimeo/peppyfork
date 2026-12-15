package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func exercise(t *testing.T, client *laraveltest.Client, name string, score models.ScoreType) models.Exercise {
	t.Helper()
	e := models.Exercise{Name: name, Category: "strength", ScoreType: score}
	if err := model.Create(client.Context(), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func subscribedMember(t *testing.T, client *laraveltest.Client, offer ...func(*factory.Faker, *models.Offer)) models.User {
	t.Helper()
	sub := client.Create(factories.Subscription.For("offer", factories.Offer.State(offer...)))
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return member
}

// records reads which of the member's results their space flags as personal records, by score.
func records(t *testing.T, client *laraveltest.Client) map[float64]bool {
	t.Helper()
	flags := map[float64]bool{}
	client.Get("/espace/performances").AssertOK().AssertInertia("MySpace/Performances").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("performances", func(list []map[string]any) bool {
				for _, p := range list {
					flags[p["value"].(float64)] = p["is_record"].(bool)
				}
				return true
			}).Etc()
		})
	return flags
}

func TestTheTeamAddsToTheCatalogueAndOnlyManagersCorrectIt(t *testing.T) {
	client, manager := newBox(t)
	coach := client.Create(factories.Coach)
	member := client.Create(factories.User)
	form := map[string]any{"name": "Thruster", "category": "weightlifting", "score_type": "load"}

	client.ActingAs(&member).PostJSON("/mouvements", form).AssertForbidden()
	client.ActingAs(&coach).PostJSON("/mouvements", form)
	e, err := model.Query[models.Exercise]().WhereEq("name", "Thruster").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if e.AuthorID == nil || *e.AuthorID != coach.ID {
		t.Errorf("author is %v, want the coach", e.AuthorID)
	}

	form["name"] = "Thruster (barre)"
	client.ActingAs(&coach).PutJSON(fmt.Sprintf("/mouvements/%d", e.ID), form).AssertForbidden()
	client.ActingAs(&coach).Delete(fmt.Sprintf("/mouvements/%d", e.ID)).AssertForbidden()
	client.ActingAs(&manager).PutJSON(fmt.Sprintf("/mouvements/%d", e.ID), form)
	client.AssertDatabaseHas("exercises", db.Values{"id": e.ID, "name": "Thruster (barre)"})

	client.ActingAs(&manager).Delete(fmt.Sprintf("/mouvements/%d", e.ID))
	client.AssertDatabaseCount("exercises", 0)
}

func TestAnExerciseWithResultsIsArchivedRatherThanDeletedOrRetyped(t *testing.T) {
	client, manager := newBox(t)
	squat := exercise(t, client, "Back Squat", models.ScoreLoad)
	member := subscribedMember(t, client)
	client.ActingAs(&member).PostJSON("/espace/performances", map[string]any{
		"exercise_id": squat.ID, "date": dateOf(time.Now()).AddDays(-1).Format("2006-01-02"), "value": 100_000, "rx": true,
	})

	client.ActingAs(&manager).Delete(fmt.Sprintf("/mouvements/%d", squat.ID)).AssertFlash("error", "Des performances sont notées sur ce mouvement : archive-le plutôt que de le supprimer")
	client.PutJSON(fmt.Sprintf("/mouvements/%d", squat.ID), map[string]any{"name": "Back Squat", "category": "strength", "score_type": "reps"})
	client.AssertDatabaseHas("exercises", db.Values{"id": squat.ID, "score_type": "load"})
	client.PutJSON(fmt.Sprintf("/mouvements/%d", squat.ID), map[string]any{"name": "Back Squat", "category": "strength", "score_type": "load", "archived": true})
	client.AssertDatabaseHas("exercises", db.Values{"id": squat.ID, "archived": true})
}

func TestARecordIsTheHeaviestLoad(t *testing.T) {
	client, _ := newBox(t)
	squat := exercise(t, client, "Back Squat", models.ScoreLoad)
	member := subscribedMember(t, client)
	client = client.ActingAs(&member)
	today := dateOf(time.Now()).AddDays(-1)
	for i, kg := range []int64{100_000, 110_000, 105_000} {
		client.PostJSON("/espace/performances", map[string]any{
			"exercise_id": squat.ID, "date": today.AddDays(i - 10).Format("2006-01-02"), "value": kg, "rx": true,
		})
	}
	// A heavier lift done scaled doesn't beat an RX one...
	client.PostJSON("/espace/performances", map[string]any{
		"exercise_id": squat.ID, "date": today.Format("2006-01-02"), "value": 120_000, "rx": false,
	})

	flags := records(t, client)
	if len(flags) != 4 || !flags[110_000] || flags[100_000] || flags[105_000] || flags[120_000] {
		t.Errorf("records are %v, want only 110 kg", flags)
	}
}

func TestARecordIsTheFastestTime(t *testing.T) {
	client, _ := newBox(t)
	fran := exercise(t, client, "Fran", models.ScoreTime)
	member := subscribedMember(t, client)
	client = client.ActingAs(&member)
	today := dateOf(time.Now()).AddDays(-1)
	for i, seconds := range []int64{300, 280, 320} {
		client.PostJSON("/espace/performances", map[string]any{
			"exercise_id": fran.ID, "date": today.AddDays(i - 10).Format("2006-01-02"), "value": seconds, "rx": true,
		})
	}
	client.PostJSON("/espace/performances", map[string]any{
		"exercise_id": fran.ID, "date": today.Format("2006-01-02"), "value": 270, "rx": true,
	}).AssertFlash("toast", "Nouveau record personnel sur Fran !")

	flags := records(t, client)
	if len(flags) != 4 || !flags[270] || flags[280] || flags[300] || flags[320] {
		t.Errorf("records are %v, want only 4:30", flags)
	}
}

func TestMembersCannotLogAPerformanceInTheFuture(t *testing.T) {
	client, _ := newBox(t)
	squat := exercise(t, client, "Back Squat", models.ScoreLoad)
	member := subscribedMember(t, client)

	client.ActingAs(&member).PostJSON("/espace/performances", map[string]any{
		"exercise_id": squat.ID, "date": dateOf(time.Now()).AddDays(3).Format("2006-01-02"), "value": 100_000, "rx": true,
	})

	client.AssertDatabaseCount("performances", 0)
}

func TestMembersOnlyChangeTheirOwnPerformances(t *testing.T) {
	client, _ := newBox(t)
	squat := exercise(t, client, "Back Squat", models.ScoreLoad)
	owner := subscribedMember(t, client)
	intruder := subscribedMember(t, client)
	day := dateOf(time.Now()).AddDays(-2).Format("2006-01-02")
	client.ActingAs(&owner).PostJSON("/espace/performances", map[string]any{"exercise_id": squat.ID, "date": day, "value": 100_000, "rx": true})
	p, err := model.Query[models.Performance]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&intruder).PutJSON(fmt.Sprintf("/espace/performances/%d", p.ID), map[string]any{"date": day, "value": 1_000, "rx": true}).AssertNotFound()
	client.ActingAs(&intruder).Delete(fmt.Sprintf("/espace/performances/%d", p.ID)).AssertNotFound()
	client.AssertDatabaseHas("performances", db.Values{"id": p.ID, "value": 100_000})

	client.ActingAs(&owner).PutJSON(fmt.Sprintf("/espace/performances/%d", p.ID), map[string]any{"date": day, "value": 102_500, "rx": false, "note": "Ceinture"})
	client.AssertDatabaseHas("performances", db.Values{"id": p.ID, "value": 102_500, "rx": false, "note": "Ceinture"})
	client.ActingAs(&owner).Delete(fmt.Sprintf("/espace/performances/%d", p.ID))
	client.AssertDatabaseCount("performances", 0)
}

func TestCoachesNoteAMembersPerformanceAndSeeItOnTheirFile(t *testing.T) {
	client, manager := newBox(t)
	deadlift := exercise(t, client, "Deadlift", models.ScoreLoad)
	coach := client.Create(factories.Coach)
	member := subscribedMember(t, client)

	client.ActingAs(&coach).PostJSON(fmt.Sprintf("/adherents/%d/performances", member.ID), map[string]any{
		"exercise_id": deadlift.ID, "date": dateOf(time.Now()).Format("2006-01-02"), "value": 140_000, "rx": true, "note": "Test day",
	})
	client.AssertDatabaseHas("performances", db.Values{"user_id": member.ID, "exercise_id": deadlift.ID, "value": 140_000, "entered_by_id": coach.ID})

	client.ActingAs(&coach).Get(fmt.Sprintf("/adherents/%d", member.ID)).AssertOK().AssertInertia("Members/Show").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("performances", 1).Count("exercises", 1).
				Equals("performances.0.is_record", true).
				Equals("performances.0.exercise.name", "Deadlift").
				Equals("performances.0.entered_by.first_name", coach.FirstName).
				Equals("performances.0.entered_by.email", "").Etc()
		})

	// The member sees it in their own log, and may correct it...
	client.ActingAs(&member).Get("/espace/performances").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("performances", 1).Equals("performances.0.entered_by.first_name", coach.FirstName).Etc()
	})

	other := client.Create(factories.Coach)
	p, _ := model.Query[models.Performance]().First(client.Context())
	client.ActingAs(&other).Delete(fmt.Sprintf("/performances/%d", p.ID))
	client.AssertDatabaseCount("performances", 1)
	client.ActingAs(&manager).Delete(fmt.Sprintf("/performances/%d", p.ID))
	client.AssertDatabaseCount("performances", 0)
}

func TestMembersScoreTheWodOfTheirClassAndSeeTheLeaderboardIfTheirFormulaShowsWhoComes(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.StartingIn(-1 * time.Hour)))
	score := models.ScoreTime
	wod := models.Workout{Date: dateOf(class.StartsAt), Title: "Fran", Visibility: models.WorkoutMembers, ScoreType: &score,
		CoachNotes: "Scaler à 30 kg"}
	if err := model.Create(client.Context(), &wod); err != nil {
		t.Fatal(err)
	}
	open := subscribedMember(t, client)
	discreet := subscribedMember(t, client, func(_ *factory.Faker, o *models.Offer) { o.ShowAttendees = false })
	for _, m := range []models.User{open, discreet} {
		if err := model.Create(client.Context(), &models.Booking{ClassID: class.ID, UserID: &m.ID, Status: models.Booked}); err != nil {
			t.Fatal(err)
		}
	}
	absent := subscribedMember(t, client)
	url := fmt.Sprintf("/espace/wods/%d", wod.ID)

	client.ActingAs(&open).PostJSON(url+"/scores", map[string]any{"value": 245, "rx": true})
	client.ActingAs(&discreet).PostJSON(url+"/scores", map[string]any{"value": 230, "rx": true})
	client.ActingAs(&discreet).PostJSON(url+"/scores", map[string]any{"value": 200, "rx": true}).
		AssertFlash("error", "Ton score sur ce WOD est déjà noté : modifie-le plutôt")
	client.AssertDatabaseCount("performances", 2)

	discreetName := discreet.FirstName + " " + string([]rune(discreet.LastName)[:1]) + "."
	client.ActingAs(&open).Get(url).AssertOK().AssertInertia("MySpace/Wod").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("workout.coach_notes", "").Equals("score.value", float64(245)).
			Count("leaderboard", 2).
			Equals("leaderboard.0.name", discreetName).Equals("leaderboard.0.mine", false).
			Equals("leaderboard.1.mine", true).Missing("leaderboard.0.user_id").Etc()
	})
	client.ActingAs(&discreet).Get(url).AssertOK().AssertProp("leaderboard", nil)

	// Today's WOD is open to whoever's formula shows it; another day's only to those who came...
	if dateOf(class.StartsAt) == dateOf(time.Now()) {
		client.ActingAs(&absent).Get(url).AssertOK()
	}
	if err := model.Update(client.Context(), &wod, db.Values{"date": wod.Date.AddDays(-1)}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&absent).Get(url).AssertNotFound()
	client.ActingAs(&absent).PostJSON(url+"/scores", map[string]any{"value": 200, "rx": true}).AssertNotFound()
}

func TestTheDemoBoxStartsWithACatalogueAndMembersWithAHistory(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")

	client.AssertDatabaseHas("exercises", db.Values{"name": "Fran", "score_type": models.ScoreTime})
	client.AssertDatabaseHas("exercises", db.Values{"name": "Back Squat", "score_type": models.ScoreLoad})
	member, err := model.Query[models.User]().WhereEq("email", "adherent@demo.fr").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&member).Get("/espace/performances").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("performances", func(list []any) bool { return len(list) > 0 }).Etc()
	})
}

func TestPerformancesCanBeAddedToADemoBoxSeededBefore(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")
	if _, err := db.Exec(client.Context(), "delete from performances"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update workouts set score_type = null"); err != nil {
		t.Fatal(err)
	}

	client.Seed("performances")
	count := func() int {
		n, err := model.Query[models.Performance]().Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return int(n)
	}
	first := count()
	client.Seed("performances")

	if first == 0 || count() != first {
		t.Errorf("performances after seeding twice: %d then %d, want the same non-zero count", first, count())
	}
	if n, err := model.Query[models.Workout]().WhereNotNull("score_type").Count(client.Context()); err != nil || n == 0 {
		t.Errorf("no demo WOD got a score type (%v)", err)
	}
}
