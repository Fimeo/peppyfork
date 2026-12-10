package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsCannotChangeTheOwnerThroughTheMemberPages(t *testing.T) {
	client, owner := newBox(t)
	admin := client.Create(factories.Admin)
	client = client.ActingAs(&admin)

	client.Put(fmt.Sprintf("/adherents/%d", owner.ID), url.Values{
		"first_name": {"Pirate"}, "last_name": {"Admin"}, "email": {"pirate@exemple.fr"},
	}).AssertNotFound()
	client.Post(fmt.Sprintf("/adherents/%d/archive", owner.ID), nil).AssertNotFound()
	client.Put(fmt.Sprintf("/adherents/%d/iban", owner.ID), url.Values{
		"iban": {"FR76 3000 6000 0112 3456 7890 189"}, "holder": {"Pirate"},
	}).AssertNotFound()
	client.Post(fmt.Sprintf("/adherents/%d/mot-de-passe", owner.ID), nil).AssertForbidden()
	client.Post(fmt.Sprintf("/equipe/%d/mot-de-passe", owner.ID), nil).AssertForbidden()

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "email": owner.Email, "status": "active", "iban_last4": ""})
	client.AssertDatabaseCount("sent_emails", 0)
}

func TestAdminsSendACoachANewPassword(t *testing.T) {
	client, _ := newBox(t)
	admin := client.Create(factories.Admin)
	coach := client.Create(factories.Coach)

	client.ActingAs(&admin).Post(fmt.Sprintf("/equipe/%d/mot-de-passe", coach.ID), nil)

	client.AssertDatabaseHas("sent_emails", db.Values{"to_email": coach.Email, "template_key": "password_reset"})
}

func TestMembersStayOutOfTheBackOffice(t *testing.T) {
	client, _ := newBox(t)
	other := client.Create(factories.User)
	member := client.Create(factories.User)
	client = client.ActingAs(&member)

	client.Get(fmt.Sprintf("/adherents/%d", other.ID)).AssertRedirect("/espace")
	client.Get("/adherents?format=json&q=a").AssertRedirect("/espace")
	client.Get("/heures/export").AssertRedirect("/espace")
	client.Put(fmt.Sprintf("/adherents/%d", other.ID), url.Values{"first_name": {"X"}}).AssertForbidden()
	client.Post("/heures", url.Values{"coach_id": {fmt.Sprint(member.ID)}}).AssertForbidden()
	client.Put("/compte/mot-de-passe", nil).AssertForbidden()
}

func TestCoachesCannotManageMembersNorMoney(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	coach := client.Create(factories.Coach)
	client = client.ActingAs(&coach)

	client.Get("/paiements/export").AssertForbidden()
	client.Post("/adherents", url.Values{"first_name": {"Zoé"}, "last_name": {"M"}, "email": {"zoe@exemple.fr"}}).AssertForbidden()
	client.Put(fmt.Sprintf("/adherents/%d", member.ID), url.Values{"first_name": {"X"}}).AssertForbidden()
	client.Put(fmt.Sprintf("/adherents/%d/iban", member.ID), url.Values{"iban": {"FR76 3000 6000 0112 3456 7890 189"}}).AssertForbidden()
	client.Post(fmt.Sprintf("/adherents/%d/archive", member.ID), nil).AssertForbidden()
	client.Post(fmt.Sprintf("/adherents/%d/mot-de-passe", member.ID), nil).AssertForbidden()
	client.Post("/equipe", nil).AssertForbidden()
}

func TestArchivedMembersCannotSignIn(t *testing.T) {
	client := tests.New(t)
	archived := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Status = "archived" }))
	member := client.Create(factories.User)

	client.Post("/connexion", url.Values{"email": {archived.Email}, "password": {"password"}}).AssertInvalid("email")
	client.Post("/connexion", url.Values{"email": {strings.ToUpper(member.Email)}, "password": {"password"}}).AssertRedirect("/")
}

func TestCoachesDoNotSeeMoneyOnAMemberProfile(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	payment := models.Payment{UserID: &member.ID, Label: "Abonnement", AmountCents: 9000, Status: "paid", Method: "cash"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/adherents/%d", member.ID)
	client.Get(path).AssertOK().AssertProp("stats.spent", 9000).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("payments", 1)
	})

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get(path).AssertOK().AssertInertia("Members/Show").
		AssertProp("stats.spent", 0).AssertProp("stats.due", 0).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("payments", 0).Count("history", 0)
		})
}

func TestCoachesDoNotSeeTheirColleaguesPayOrContactDetails(t *testing.T) {
	client, _ := newBox(t)
	colleague := client.Create(factories.Coach)
	coach := client.Create(factories.Coach)

	client.ActingAs(&coach).Get("/heures").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Each("coaches", func(c *webtest.JSON) {
			c.Equals("hourly_rate_cents", 0).Equals("phone", "").Equals("email", "").Etc()
		})
		props.Count("report", 1).Equals("report.0.coach.id", coach.ID)
	})
	client.ActingAs(&coach).Get(fmt.Sprintf("/heures/export?coach=%d", colleague.ID)).AssertOK().
		AssertSee(coach.FirstName).AssertDontSee(colleague.LastName)
}

func TestCoachesLogTimeOnlyForThemselvesAndManagersOnlyForTheTeam(t *testing.T) {
	client, _ := newBox(t)
	colleague := client.Create(factories.Coach)
	coach := client.Create(factories.Coach)
	member := client.Create(factories.User)
	entry := func(coachID int64) url.Values {
		return url.Values{"coach_id": {fmt.Sprint(coachID)}, "date": {"2026-12-01"}, "minutes": {"60"}, "kind": {"admin"}}
	}

	client.ActingAs(&coach).Post("/heures", entry(colleague.ID)).AssertForbidden()
	client.Post("/heures", entry(member.ID)).AssertInvalid("coach_id")
	client.Post("/heures", entry(coach.ID))

	client.AssertDatabaseCount("coach_time_entries", 1)
	client.AssertDatabaseHas("coach_time_entries", db.Values{"coach_id": coach.ID})
}

func TestMembersSeeOnlyTheirCoachsName(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	class := client.Create(factories.Class.State(factories.StartingIn(2*time.Hour), func(_ *factory.Faker, c *models.Class) {
		c.CoachID = &coach.ID
	}))

	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID)).AssertOK().
		AssertProp("session.coach.first_name", coach.FirstName).
		AssertProp("session.coach.email", "").
		AssertProp("session.coach.phone", "").
		AssertProp("session.coach.hourly_rate_cents", 0)
}

func TestMembersDoNotSeeTheTeamsNotesAboutThem(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.Notes = "Tarif ami du gérant"
	}))
	if _, err := db.Exec(client.Context(), "update users set notes = 'Paie souvent en retard' where id = ?", sub.UserID); err != nil {
		t.Fatal(err)
	}
	member, _ := model.Find[models.User](client.Context(), sub.UserID)

	client.ActingAs(&member).Get("/espace/compte").AssertOK().
		AssertProp("me.email", member.Email).
		AssertPropMissing("me.notes").
		AssertProp("subscriptions.0.notes", "").
		AssertDontSee("Paie souvent en retard").
		AssertDontSee("Tarif ami")
}

func TestADuplicateEmailIsRefusedInFrench(t *testing.T) {
	client, _ := newBox(t)
	taken := client.Create(factories.User)

	client.Post("/adherents", url.Values{"first_name": {"Zoé"}, "last_name": {"Martin"}, "email": {strings.ToUpper(taken.Email)}}).
		AssertInvalidMessage("email", "Cet e-mail est déjà utilisé")
}

func TestThePlanningShowsCoachesByNameOnly(t *testing.T) {
	client, _ := newBox(t)
	colleague := client.Create(factories.Coach.State(func(_ *factory.Faker, u *models.User) {
		u.Phone, u.HourlyRateCents = "0611223344", 4500
	}))
	coach := client.Create(factories.Coach)
	class := client.Create(factories.Class.State(factories.StartingIn(2*time.Hour), func(_ *factory.Faker, c *models.Class) {
		c.CoachID = &colleague.ID
	}))

	for _, page := range []string{"/planning", fmt.Sprintf("/cours/%d", class.ID), "/"} {
		client.ActingAs(&coach).Get(page).AssertOK().AssertDontSee("0611223344").AssertDontSee(colleague.Email)
	}
}

func TestOnlyTheOwnerChangesAnotherAdminsAccount(t *testing.T) {
	client, owner := newBox(t)
	admin := client.Create(factories.Admin)
	other := client.Create(factories.Admin)
	form := url.Values{"first_name": {"Pirate"}, "last_name": {"Admin"}, "email": {other.Email}, "role": {string(models.Coach)}, "status": {"archived"}}

	client.ActingAs(&admin).Put(fmt.Sprintf("/equipe/%d", other.ID), form).AssertForbidden()
	client.ActingAs(&admin).Post(fmt.Sprintf("/equipe/%d/mot-de-passe", other.ID), nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "role": models.Admin, "status": "active"})

	client.ActingAs(&owner).Put(fmt.Sprintf("/equipe/%d", other.ID), form)
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "role": models.Coach})
}
