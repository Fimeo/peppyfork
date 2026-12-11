package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/planning").AssertRedirect("/connexion")
}

func TestMembersAreSentToTheirOwnSpace(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	client = client.ActingAs(&member)

	client.Get("/planning").AssertRedirect("/espace")
	client.Post("/cours", nil).AssertForbidden()
	client.Get("/espace").AssertOK().AssertInertia("MySpace/Planning")
}

func TestTheTeamStaysInTheBackOffice(t *testing.T) {
	client, _ := newBox(t)

	client.Get("/espace").AssertRedirect("/")
}

func TestCoachesSeeThePlanningButNotTheManagerPages(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)
	client = client.ActingAs(&coach)

	client.Get("/planning").AssertOK().AssertInertia("Planning/Index")
	for _, path := range []string{"/paiements", "/formules", "/equipe", "/parametres", "/historique"} {
		client.Get(path).AssertForbidden()
	}
}

func TestManagersOpenEveryPage(t *testing.T) {
	client, _ := newBox(t)

	for _, path := range []string{"/", "/planning", "/planning/modeles", "/programmation", "/adherents", "/paiements",
		"/formules", "/boutique", "/feed", "/emails", "/relances", "/equipe", "/heures", "/historique", "/parametres", "/compte"} {
		client.Get(path).AssertOK()
	}
}

func TestTheHelpIsForSignedInPeopleOnly(t *testing.T) {
	client, _ := newBox(t)
	client.Get("/aide").AssertOK().AssertInertia("Help/Index")

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get("/aide").AssertOK().AssertInertia("Help/Index")

	member := client.Create(factories.User)
	client.ActingAs(&member).Get("/espace/aide").AssertOK().AssertInertia("Help/Index")

	tests.New(t).Get("/aide").AssertRedirect("/connexion")
}
