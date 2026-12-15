package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheTeamSharesATaskListWithItsOwnViews(t *testing.T) {
	client, manager := newBox(t)
	coach := client.Create(factories.Coach)
	member := client.Create(factories.User)
	today := date.Today(client.Context())

	client.Post("/taches", url.Values{"title": {"Appeler pour le certificat"}, "assignee_id": {fmt.Sprint(coach.ID)},
		"member_id": {fmt.Sprint(member.ID)}, "due_on": {today.AddDays(-1).Format("2006-01-02")}}).AssertFlash("toast", "Tâche ajoutée")
	client.Post("/taches", url.Values{"title": {"Commander des bandes"}})
	client.Post("/taches", url.Values{"title": {"Préparer la compétition"}, "assignee_id": {fmt.Sprint(manager.ID)},
		"due_on": {today.AddDays(3).Format("2006-01-02")}})
	client.Post("/taches", url.Values{"title": {"Pour un adhérent"}, "assignee_id": {fmt.Sprint(member.ID)}}).AssertInvalid("assignee_id")
	client.AssertDatabaseHas("staff_tasks", db.Values{"title": "Appeler pour le certificat", "member_id": member.ID, "created_by_id": manager.ID, "status": models.TaskTodo})

	// A manager's own list holds their tasks and the ones nobody was given...
	client.Get("/taches").AssertProp("tasks_due", 2).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("tasks", 2).Equals("counts.mine", 2).Equals("counts.all", 3).Equals("counts.overdue", 1)
	})
	client.Get("/taches?vue=overdue").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("tasks", 1).Equals("tasks.0.title", "Appeler pour le certificat").Equals("tasks.0.member.id", float64(member.ID))
	})
	asCoach := client.ActingAs(&coach)
	asCoach.Get("/taches").AssertProp("tasks_due", 1).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("tasks", 1).Equals("tasks.0.title", "Appeler pour le certificat")
	})

	call, _ := model.Query[models.Task]().WhereEq("title", "Appeler pour le certificat").First(client.Context())
	contest, _ := model.Query[models.Task]().WhereEq("title", "Préparer la compétition").First(client.Context())

	asCoach.Put(fmt.Sprintf("/taches/%d", contest.ID), url.Values{"title": {"Autre chose"}}).AssertForbidden()
	asCoach.Delete(fmt.Sprintf("/taches/%d", contest.ID)).AssertForbidden()
	asCoach.Put(fmt.Sprintf("/taches/%d", call.ID), url.Values{"title": {"Appeler pour le certificat médical"},
		"assignee_id": {fmt.Sprint(coach.ID)}}).AssertFlash("toast", "Tâche modifiée")
	client.AssertDatabaseHas("staff_tasks", db.Values{"id": call.ID, "title": "Appeler pour le certificat médical", "due_on": nil})

	asCoach.Post(fmt.Sprintf("/taches/%d/fait", call.ID), nil).AssertFlash("toast", "Tâche faite")
	client.AssertDatabaseHas("staff_tasks", db.Values{"id": call.ID, "status": models.TaskDone, "done_by_id": coach.ID})
	asCoach.Get("/taches?vue=done").AssertProp("tasks_due", 0).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("tasks", 1)
	})
	asCoach.Delete(fmt.Sprintf("/taches/%d/fait", call.ID))
	client.AssertDatabaseHas("staff_tasks", db.Values{"id": call.ID, "status": models.TaskTodo, "done_at": nil})

	client.Delete(fmt.Sprintf("/taches/%d", contest.ID)).AssertFlash("toast", "Tâche supprimée")
	client.AssertDatabaseMissing("staff_tasks", db.Values{"id": contest.ID})
}

func TestMembersHaveNoAccessToTheTasks(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	asMember := client.ActingAs(&member)
	asMember.Get("/taches").AssertRedirect("/espace")
	asMember.Post("/taches", url.Values{"title": {"x"}}).AssertForbidden()
}

func TestFollowUpTasksAreCreatedOnce(t *testing.T) {
	client, _ := newBox(t)
	away := client.Create(factories.Subscription)
	regular := client.Create(factories.Subscription)
	client.Travel(20 * 24 * time.Hour)
	today := date.Today(client.Context())
	end := today.AddDays(5)
	ending := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.EndDate = &end }))
	renewed := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.EndDate = &end }))
	next := models.Subscription{UserID: renewed.UserID, OfferID: renewed.OfferID, Status: models.Pending, StartDate: end.AddDays(1), PriceCents: 8900}
	if err := model.Create(client.Context(), &next); err != nil {
		t.Fatal(err)
	}
	// The regular member came to a class last week...
	class := client.Create(factories.Class.State(func(_ *factory.Faker, c *models.Class) {
		c.StartsAt = date.Now(client.Context()).AddDate(0, 0, -7)
		c.EndsAt = c.StartsAt.Add(time.Hour)
	}))
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(regular.UserID)}, "force": {"true"}})

	for range 2 {
		if _, err := actions.CreateFollowUpTasks(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("staff_tasks", db.Values{"member_id": away.UserID, "auto_key": fmt.Sprintf("inactive:%d:never", away.UserID), "assignee_id": nil})
	client.AssertDatabaseHas("staff_tasks", db.Values{"member_id": ending.UserID, "auto_key": fmt.Sprintf("expiring:%d", ending.ID)})
	client.AssertDatabaseMissing("staff_tasks", db.Values{"member_id": regular.UserID})
	client.AssertDatabaseMissing("staff_tasks", db.Values{"auto_key": fmt.Sprintf("expiring:%d", renewed.ID)})
	client.AssertDatabaseCount("staff_tasks", 2)

	// Done, a follow-up is not created again...
	if _, err := db.Table("staff_tasks").Update(client.Context(), db.Values{"status": models.TaskDone}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.CreateFollowUpTasks(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("staff_tasks", 2)
}

func TestTheDemoBoxHasNotesTasksAndAbsences(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")

	client.AssertDatabaseHas("member_notes", db.Values{"pinned": true, "visibility": models.NoteForTeam})
	client.AssertDatabaseHas("staff_tasks", db.Values{"status": models.TaskTodo})
	client.AssertDatabaseHas("box_settings", db.Values{"no_show_ban_after": 3})
	if n, err := model.Query[models.NoShow]().Count(client.Context()); err != nil || n == 0 {
		t.Fatalf("the demo box has %d absences (%v)", n, err)
	}
}

func TestTheDemoBoxHasWhatTheGuidedToursShow(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")

	client.AssertDatabaseHas("bookings", db.Values{"status": models.LateCancel})
	client.AssertDatabaseHas("bookings", db.Values{"checkin_method": "qr"})
	client.AssertDatabaseHas("subscriptions", db.Values{"status": models.Paused})
	client.AssertDatabaseHas("api_tokens", db.Values{"name": "iPhone de Léa"})
	client.AssertDatabaseHas("users", db.Values{"role": models.Member, "status": "archived"})
	client.AssertDatabaseHas("sent_emails", db.Values{"to_email": "adherent@demo.fr", "template_key": "welcome"})
}
