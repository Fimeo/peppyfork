package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func addNote(t *testing.T, client *laraveltest.Client, memberID int64, body, visibility string, pinned bool) {
	t.Helper()
	client.Post(fmt.Sprintf("/adherents/%d/notes", memberID), url.Values{
		"body": {body}, "visibility": {visibility}, "pinned": {fmt.Sprint(pinned)},
	}).AssertFlash("toast", "Note ajoutée")
}

func TestCoachesReadTheTeamsNotesButNotTheManagersOnes(t *testing.T) {
	client, manager := newBox(t)
	member := client.Create(factories.User)
	coach := client.Create(factories.Coach)
	addNote(t, client, member.ID, "Genou fragile", models.NoteForTeam, true)
	addNote(t, client, member.ID, "Échéancier pour l'impayé", models.NoteForManagers, false)
	client.AssertDatabaseHas("member_notes", db.Values{"member_id": member.ID, "author_id": manager.ID, "pinned": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "member_note", "action": "created", "actor_id": manager.ID})

	path := fmt.Sprintf("/adherents/%d", member.ID)
	client.Get(path).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("notes", 2).Equals("notes.0.body", "Genou fragile")
	})
	asCoach := client.ActingAs(&coach)
	asCoach.Get(path).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("notes", 1).Equals("notes.0.body", "Genou fragile")
	})

	// A coach's own private note stays readable to them...
	addNote(t, asCoach, member.ID, "À recadrer sur la ponctualité", models.NoteForManagers, false)
	asCoach.Get(path).AssertInertiaMatches(func(props *webtest.JSON) { props.Count("notes", 2) })
}

func TestOnlyTheAuthorOrAManagerEditsANote(t *testing.T) {
	client, manager := newBox(t)
	member := client.Create(factories.User)
	author, colleague := client.Create(factories.Coach), client.Create(factories.Coach)
	addNote(t, client.ActingAs(&author), member.ID, "Objectif : double-unders", models.NoteForTeam, false)
	note, err := model.Query[models.MemberNote]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/notes/%d", note.ID)
	change := url.Values{"body": {"Objectif : 50 double-unders"}, "visibility": {models.NoteForTeam}, "pinned": {"true"}}

	asColleague := client.ActingAs(&colleague)
	asColleague.Put(path, change).AssertForbidden()
	asColleague.Delete(path).AssertForbidden()

	client.ActingAs(&author).Put(path, change).AssertFlash("toast", "Note modifiée")
	client.AssertDatabaseHas("member_notes", db.Values{"id": note.ID, "body": "Objectif : 50 double-unders", "pinned": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "member_note", "entity_id": note.ID, "action": "updated"})

	client.ActingAs(&manager).Delete(path).AssertFlash("toast", "Note supprimée")
	client.AssertDatabaseMissing("member_notes", db.Values{"id": note.ID})
}

func TestPinnedNotesShowOnTheClassTheMemberBooked(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	class := client.Create(factories.Class)
	client.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), url.Values{"user_id": {fmt.Sprint(sub.UserID)}})
	addNote(t, client, sub.UserID, "Blessure à l'épaule : pas de kipping", models.NoteForTeam, true)
	addNote(t, client, sub.UserID, "Aime les WODs longs", models.NoteForTeam, false)
	addNote(t, client, sub.UserID, "Dossier impayé en cours", models.NoteForManagers, true)

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get(fmt.Sprintf("/cours/%d", class.ID)).AssertInertiaMatches(func(props *webtest.JSON) {
		key := fmt.Sprintf("alerts.%d", sub.UserID)
		props.Count(key, 1).Equals(key+".0.body", "Blessure à l'épaule : pas de kipping")
	})
}
