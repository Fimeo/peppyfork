package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func TestADropInCreatesAnAccountWithAPhoneNumber(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class)

	client.Post(fmt.Sprintf("/cours/%d/invites", class.ID), url.Values{
		"kind": {"dropin"}, "first_name": {"Jean"}, "last_name": {"Visiteur"}, "email": {"jean@visiteur.fr"},
		"phone": {"06 11 22 33 44"}, "price_cents": {"2000"}, "paid": {"true"}, "method": {"card"},
	})

	client.AssertDatabaseHas("users", db.Values{"email": "jean@visiteur.fr", "phone": "06 11 22 33 44", "role": models.Member})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "kind": "dropin", "guest_name": "Jean Visiteur"})
	client.AssertDatabaseHas("payments", db.Values{"amount_cents": 2000, "status": "paid"})
}

func TestADropInNeedsAPhoneNumber(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class)

	client.Post(fmt.Sprintf("/cours/%d/invites", class.ID), url.Values{
		"kind": {"dropin"}, "first_name": {"Jean"}, "last_name": {"Visiteur"}, "email": {"jean@visiteur.fr"}, "method": {"card"},
	}).AssertInvalid("phone")

	client.AssertDatabaseCount("bookings", 0)
	client.AssertDatabaseMissing("users", db.Values{"email": "jean@visiteur.fr"})
}

func TestATrialForAnExistingAccountKeepsItsNewPhoneNumber(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	class := client.Create(factories.Class)

	client.Post(fmt.Sprintf("/cours/%d/invites", class.ID), url.Values{
		"kind": {"trial"}, "user_id": {fmt.Sprint(member.ID)}, "phone": {"07 00 00 00 01"}, "method": {"free"},
	})

	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "phone": "07 00 00 00 01"})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "kind": "trial"})
}
