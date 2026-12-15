package feature_test

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/handlers/support"
	"app/models"
	"app/tests"
)

func TestChangingThePasswordSignsTheAPIDevicesOut(t *testing.T) {
	api, member := apiMember(t)
	web := tests.NewBrowser(api)
	logIn(web, member, false)

	web.Put("/espace/mot-de-passe", newPassword("password")).AssertValid()

	api.Get("/api/v1/me").AssertUnauthorized()
	api.AssertDatabaseCount("api_tokens", 0)
}

func TestArchivingAMemberSignsTheirAPIDevicesOut(t *testing.T) {
	api, member := apiMember(t)
	manager := tests.NewBrowser(api)
	owner := manager.Create(factories.Manager)
	manager.ActingAs(&owner).Post(fmt.Sprintf("/adherents/%d/archive", member.ID), url.Values{})

	api.Get("/api/v1/me").AssertUnauthorized()
	api.AssertDatabaseCount("api_tokens", 0)
}

func TestATokenLeftUnusedForMonthsStopsWorking(t *testing.T) {
	api, member := apiMember(t)
	if _, err := db.Table("api_tokens").WhereEq("user_id", member.ID).
		Update(api.Context(), db.Values{"last_used_at": time.Now().Add(-models.APITokenIdleLimit - time.Hour)}); err != nil {
		t.Fatal(err)
	}

	api.Get("/api/v1/me").AssertUnauthorized()
	api.AssertDatabaseCount("api_tokens", 0)
}

func TestMembersSeeAndSignOutTheirDevices(t *testing.T) {
	api, member := apiMember(t)
	other := tests.NewBrowser(api)
	other.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password", "device": "tablette"}).AssertCreated()
	stranger := api.Create(factories.User)
	theirs := models.APIToken{UserID: stranger.ID, Name: "autre", TokenHash: "x"}
	if err := model.Create(api.Context(), &theirs); err != nil {
		t.Fatal(err)
	}

	res := api.Get("/api/v1/devices").AssertOK()
	body := string(res.Body)
	if !strings.Contains(body, `"tablette"`) || !strings.Contains(body, `"current":true`) || strings.Contains(body, `"autre"`) {
		t.Fatalf("devices list: %s", body)
	}
	api.Delete(fmt.Sprintf("/api/v1/devices/%d", theirs.ID)).AssertNotFound()

	tablet, err := model.Query[models.APIToken]().WhereEq("user_id", member.ID).WhereEq("name", "tablette").First(api.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.Delete(fmt.Sprintf("/api/v1/devices/%d", tablet.ID)).AssertNoContent()
	api.AssertDatabaseMissing("api_tokens", db.Values{"id": tablet.ID})
	api.Get("/api/v1/me").AssertOK()
}

func TestCoachesDoNotSeeAMembersBankDetails(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if _, err := db.Table("users").WhereEq("id", member.ID).
		Update(client.Context(), db.Values{"iban_last4": "1234", "iban_holder": "Léa Martin"}); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/adherents/%d", member.ID)
	client.Get(path).AssertOK().AssertProp("member.iban_last4", "1234")

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get(path).AssertOK().
		AssertProp("member.iban_last4", "").AssertProp("member.iban_holder", "")
}

func TestExportedCellsNeverRunAsSpreadsheetFormulas(t *testing.T) {
	var out bytes.Buffer
	if err := support.NewCSV(&out).WriteAll([][]string{{"=HYPERLINK(\"x\")", "+33 6", "@SUM(A1)", "-12,50", "-cmd", "Léa"}}); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "\"'=HYPERLINK(\"\"x\"\")\";'+33 6;'@SUM(A1);-12,50;'-cmd;Léa\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnArchivedMembersPersonalDataCanBeErased(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	path := fmt.Sprintf("/adherents/%d", member.ID)

	client.Post(path+"/anonymisation", url.Values{}).AssertFlash("error", "Archive d'abord le compte : ses réservations et formules en cours doivent être closes")
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "email": member.Email})

	client.Post(path+"/archive", url.Values{})
	client.Post(path+"/anonymisation", url.Values{})

	client.AssertDatabaseMissing("users", db.Values{"id": member.ID, "email": member.Email})
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "email": fmt.Sprintf("anonyme-%d@invalid.local", member.ID)})
}

func TestAManagerExportsAMembersData(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	res := client.Get(fmt.Sprintf("/adherents/%d/export", member.ID)).AssertOK()
	if !strings.Contains(string(res.Body), member.Email) {
		t.Fatalf("export lacks the member's email: %s", res.Body)
	}

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get(fmt.Sprintf("/adherents/%d/export", member.ID)).AssertForbidden()
}

func TestOldLoginCodesAndEmailBodiesArePurged(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if err := actions.SendLoginCode(client.Context(), member, models.CodeByEmail); err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	if _, err := db.Table("login_codes").Update(ctx, db.Values{"expires_at": time.Now().Add(-48 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("sent_emails").Update(ctx, db.Values{"created_at": time.Now().AddDate(-3, 0, 0)}); err != nil {
		t.Fatal(err)
	}

	if _, err := actions.PurgePersonalData(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("login_codes", 0)
	client.AssertDatabaseHas("sent_emails", db.Values{"to_email": member.Email, "body": ""})
}
