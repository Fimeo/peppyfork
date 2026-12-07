package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestADraftPostAndAnInactiveProductStayAsSaved(t *testing.T) {
	client, _ := newBox(t)

	client.Post("/feed", url.Values{"title": {"Brouillon"}, "body": {"Pas encore prêt"}, "published": {"false"}, "audience": {"all"}})
	client.Post("/produits", url.Values{"name": {"Ancien shaker"}, "category": {"Accessoires"}, "price_cents": {"1000"},
		"stock": {"0"}, "low_stock_threshold": {"0"}, "active": {"false"}})

	client.AssertDatabaseHas("feed_posts", db.Values{"title": "Brouillon", "published": false})
	client.AssertDatabaseHas("products", db.Values{"name": "Ancien shaker", "active": false, "low_stock_threshold": 0})
}

func TestASubscriptionFromThe31stIsBilledOnTheLastDayOfShorterMonths(t *testing.T) {
	client, _ := newBox(t)
	paris, _ := time.LoadLocation("Europe/Paris")
	start, _ := date.Parse("2027-01-31")
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.StartDate = start }))
	client.TravelTo(time.Date(2027, 4, 30, 6, 0, 0, 0, paris))

	created, err := actions.BillMemberships(client.Context())
	if err != nil || created != 1 {
		t.Fatalf("billed %d subscriptions (%v), want 1", created, err)
	}
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "due_date": "2027-04-30", "status": "pending"})
}

func TestMembersReadTheirOwnRefusalMessages(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))

	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil).
		AssertFlash("error", "Tu n'as pas de formule valide pour ce cours : passe à l'accueil ou choisis une formule")
}

func TestATemporaryPasswordIsNotKeptInTheEmailHistory(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if err := model.Update(client.Context(), &member, db.Values{"email": "zoe@example.com"}); err != nil {
		t.Fatal(err)
	}

	if err := actions.ResetPassword(client.Context(), member); err != nil {
		t.Fatal(err)
	}

	sent, err := model.Query[models.SentEmail]().WhereEq("user_id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := "Voici ton nouveau mot de passe provisoire : {{mot_de_passe}}"; !strings.Contains(sent.Body, want) {
		t.Fatalf("stored body %q, want the password placeholder kept", sent.Body)
	}
}
