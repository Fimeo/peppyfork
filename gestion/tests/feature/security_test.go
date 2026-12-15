package feature_test

import (
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWithoutAPaymentProviderProductionNeverOpensTheDemoPaymentPage(t *testing.T) {
	client, _ := newBox(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_URL": "http://example.com", "PAYMENT_PROVIDER": "none"}))
	offer := client.Create(onlineOffer)
	member := client.Create(factories.User)

	buy(client, member, url.Values{"kind": {"offer"}, "offer_id": {fmt.Sprint(offer.ID)}}).
		AssertFlash("error", "Le paiement en ligne n'est pas configuré pour la box : passe à l'accueil")
	client.AssertDatabaseMissing("subscriptions", map[string]any{"user_id": member.ID, "status": models.Active})
	payment := models.Payment{UserID: &member.ID, Label: "Drop-in", AmountCents: 1500, Status: "pending"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	signed, err := urls.TemporarySignedRoute(client.Context(), "demo-charge", time.Hour, "payment", payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&member).Post(signed, url.Values{}).AssertNotFound()
	client.AssertDatabaseHas("payments", map[string]any{"id": payment.ID, "status": "pending"})
}

func TestParallelWrongPasswordsCannotSlipPastTheLimit(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)

	var wg sync.WaitGroup
	statuses := make(chan int, 12)
	for range 12 {
		wg.Go(func() {
			res := tests.NewBrowser(client).PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "wrong"})
			statuses <- res.Status
		})
	}
	wg.Wait()
	close(statuses)
	refused := 0
	for s := range statuses {
		if s == 429 {
			refused++
		}
	}
	if refused < 7 {
		t.Errorf("%d of 12 parallel tries throttled, want at least 7 past the limit of 5", refused)
	}
}

func TestALoginCodeIsSpentAfterFiveWrongTriesEvenInParallel(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if err := actions.SendLoginCode(client.Context(), member, models.CodeByEmail); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := actions.UseLoginCode(client.Context(), member, "000000"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	client.AssertDatabaseHas("login_codes", map[string]any{"user_id": member.ID, "attempts": 5})
}

func TestTheReadinessCheckReachesTheDatabaseAndCache(t *testing.T) {
	client, _ := newBox(t)
	tests.NewBrowser(client).Get("/ready").AssertOK().AssertJSON(map[string]any{"database": "ok", "cache": "ok"})
}

func TestMembersNeverSeeTheTeamsNotesOnAClass(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class.State(factories.StartingIn(26 * time.Hour)))
	if _, err := db.Table("classes").WhereEq("id", class.ID).Update(client.Context(), db.Values{"notes": "Prévoir les clés"}); err != nil {
		t.Fatal(err)
	}
	member := client.Create(factories.User)
	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID)).AssertOK().AssertProp("session.notes", "")
}
