package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func logIn(client *laraveltest.Client, user models.User, remember bool) {
	client.Post("/connexion", url.Values{"email": {user.Email}, "password": {"password"}, "remember": {fmt.Sprint(remember)}}).
		AssertAuthenticatedAs(&user)
}

func newPassword(current string) url.Values {
	return url.Values{"current_password": {current}, "password": {"nouveau-mot-de-passe"}, "password_confirmation": {"nouveau-mot-de-passe"}}
}

func TestChangingMyPasswordLogsOutMyOtherDevices(t *testing.T) {
	client, _ := newBox(t)
	coach := client.Create(factories.Coach)
	laptop := tests.NewBrowser(client)
	logIn(laptop, coach, false)
	phone := tests.NewBrowser(client)
	logIn(phone, coach, true)

	laptop.Put("/compte/mot-de-passe", newPassword("password")).AssertFlash("toast", "Mot de passe modifié, tes autres sessions sont déconnectées")

	laptop.Get("/compte").AssertOK().AssertAuthenticatedAs(&coach)
	phone.Get("/compte").AssertRedirect("/connexion")
	phone.Get("/compte").AssertRedirect("/connexion")
}

func TestAMemberChangingTheirPasswordLogsOutTheirOtherDevices(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	laptop := tests.NewBrowser(client)
	logIn(laptop, member, true)
	phone := tests.NewBrowser(client)
	logIn(phone, member, true)

	laptop.Put("/espace/mot-de-passe", newPassword("wrong")).AssertInvalid("current_password")
	phone.Get("/espace/compte").AssertOK().AssertAuthenticatedAs(&member)

	laptop.Put("/espace/mot-de-passe", newPassword("password")).AssertValid()

	laptop.Get("/espace/compte").AssertOK().AssertAuthenticatedAs(&member)
	phone.Get("/espace/compte").AssertRedirect("/connexion")
}

func TestATemporaryPasswordFromTheTeamLogsOutEverySessionOfTheAccount(t *testing.T) {
	client, _ := newBox(t)
	queuetest.New(client)
	member := client.Create(factories.User)
	laptop := tests.NewBrowser(client)
	logIn(laptop, member, true)
	phone := tests.NewBrowser(client)
	logIn(phone, member, false)

	client.Post(fmt.Sprintf("/adherents/%d/mot-de-passe", member.ID), nil).
		AssertFlash("toast", "Nouveau mot de passe envoyé à "+member.Email+", ses sessions ouvertes sont déconnectées")

	laptop.Get("/espace/compte").AssertRedirect("/connexion")
	phone.Get("/espace/compte").AssertRedirect("/connexion")
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": member.ID, "template_key": "password_reset"})
	client.Get("/adherents").AssertOK()
}
