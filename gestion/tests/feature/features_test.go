package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
)

func switchOff(t *testing.T, client *laraveltest.Client, flags ...features.Flag) {
	t.Helper()
	box, err := models.Box(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range flags {
		if err := feature.For(&box).Deactivate(client.Context(), flag); err != nil {
			t.Fatal(err)
		}
	}
}

func TestANewBoxStartsWithTheCoreOnly(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Manager)
	staff := client.ActingAs(&manager)

	staff.Get("/planning").AssertOK()
	staff.Get("/adherents").AssertOK()
	staff.Get("/paiements").AssertOK()
	staff.Get("/").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("features.feed", false).Equals("features.programming", false).Missing("tasks_due")
	})
	for _, path := range []string{"/programmation", "/feed", "/galerie", "/boutique", "/statistiques", "/prospects", "/taches", "/factures", "/heures"} {
		staff.Get(path).AssertNotFound()
	}
	client.Get("/essai").AssertNotFound()
	client.Get("/api/v1/box").AssertNotFound()
}

func TestAFeatureSwitchedOffDisappearsAndComesBack(t *testing.T) {
	client, _ := newBox(t)
	client.Get("/feed").AssertOK()
	client.Get("/").AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("features.feed", true) })

	client.Command("features:off feed").AssertSuccessful().AssertErrorOutputContains("feed : off")
	client.Get("/feed").AssertNotFound()
	client.Get("/").AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("features.feed", false) })

	client.Command("features:on feed").AssertSuccessful()
	client.Get("/feed").AssertOK()
}

func TestTheFeaturesCommandListsEveryFlagAndRefusesUnknownOnes(t *testing.T) {
	client, _ := newBox(t)
	client.Command("features:off --all").AssertSuccessful()
	client.Command("features").AssertSuccessful().AssertOutputContains("programming").AssertOutputContains("member_api")
	client.Command("features:on nope").AssertFailed()
	client.Get("/programmation").AssertNotFound()
	client.Get("/planning").AssertOK()
}

func TestTheMemberAPIAnswersOnlyWhenTheBoxHasIt(t *testing.T) {
	client, member := apiMember(t)
	client.Get("/api/v1/workouts").AssertOK()

	switchOff(t, client, features.Programming)
	client.Get("/api/v1/workouts").AssertNotFound()
	client.Get("/api/v1/me").AssertOK()

	switchOff(t, client, features.MemberAPI)
	client.Get("/api/v1/me").AssertNotFound()
	client.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password"}).AssertNotFound()
}

func TestSwitchedOffFeaturesRunNothingInTheBackground(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	refusedPayment(t, client, member.ID, time.Date(2026, 12, 1, 10, 0, 0, 0, paris()))
	client.TravelTo(time.Date(2026, 12, 20, 9, 30, 0, 0, paris()))
	switchOff(t, client, features.Dunning, features.Invoices)

	if sent, err := actions.RunDunning(client.Context()); err != nil || sent != 0 {
		t.Errorf("dunning sent %d reminders (%v) while switched off", sent, err)
	}
	suspended, err := actions.BookingSuspension(client.Context(), member.ID)
	if err != nil || suspended != nil {
		t.Errorf("bookings suspended without dunning: %v %v", suspended, err)
	}

	paid := models.Payment{UserID: &member.ID, Label: "Drop-in", AmountCents: 1500, Status: "paid", Method: "card"}
	if err := model.Create(client.Context(), &paid); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("invoices", 0)
}

func TestManagersSwitchFeaturesFromTheSettings(t *testing.T) {
	client, _ := newBox(t)
	client.Get("/parametres/fonctionnalites").AssertOK().AssertInertia("Settings/Features").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("catalogue", len(features.Catalogue)).Equals("catalogue.0.name", "programming").Equals("catalogue.0.on", true).Equals("features.feed", true)
		})

	client.PutJSON("/parametres/fonctionnalites/feed", map[string]bool{"on": false}).AssertFlash("toast", "Actus : éteinte")
	client.Get("/feed").AssertNotFound()
	client.AssertDatabaseHas("audit_logs", map[string]any{"entity_type": "feature", "summary": "Fonctionnalité « Actus » désactivée"})

	client.PutJSON("/parametres/fonctionnalites/feed", map[string]bool{"on": true})
	client.Get("/feed").AssertOK()
	client.PutJSON("/parametres/fonctionnalites/nope", map[string]bool{"on": true}).AssertNotFound()
}

func TestLoginCodesWaitForTheMemberAPI(t *testing.T) {
	client, _ := newBox(t)
	switchOff(t, client, features.MemberAPI, features.LoginCodes)

	client.PutJSON("/parametres/fonctionnalites/login_codes", map[string]bool{"on": true}).
		AssertFlash("error", "Allume d'abord « API adhérent & Peppy+ » : Connexion par code en a besoin.")
	if on, _ := features.On(client.Context(), features.LoginCodes); on {
		t.Error("login codes switched on without the member API")
	}
}

func TestOnlyManagersSwitchFeatures(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get("/parametres/fonctionnalites").AssertForbidden()
	client.ActingAs(&coach).PutJSON("/parametres/fonctionnalites/feed", map[string]bool{"on": false}).AssertForbidden()
}
