package feature_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/smstest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

type issued struct {
	Token string `json:"token"`
	User  struct {
		ID    int64  `json:"id"`
		Notes string `json:"notes"`
	} `json:"user"`
}

// apiMember signs a member with a running subscription in to the API and returns a client that sends
// their token.
func apiMember(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	guest := tests.NewBrowser(client)
	token := guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password", "device": "test"}).
		AssertCreated().JSON[issued]().Token
	return guest.WithToken(token), member
}

func TestMembersGetATokenAndUseTheAPIWithIt(t *testing.T) {
	client, member := apiMember(t)

	client.Get("/api/v1/me").AssertOK().AssertJSONPath("user.id", float64(member.ID))
	client.AssertDatabaseCount("api_tokens", 1)

	client.Delete("/api/v1/tokens/current").AssertNoContent()
	client.Get("/api/v1/me").AssertUnauthorized()
}

func TestTheAPIRefusesWrongPasswordsTheTeamAndArchivedMembers(t *testing.T) {
	client, manager := newBox(t)
	guest := tests.NewBrowser(client)
	member := client.Create(factories.User)

	guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "wrong"}).AssertUnprocessable()
	guest.PostJSON("/api/v1/tokens", map[string]string{"email": manager.Email, "password": "password"}).AssertUnprocessable()
	client.AssertDatabaseCount("api_tokens", 0)

	token := guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password"}).
		AssertCreated().JSON[issued]().Token
	if _, err := db.Exec(client.Context(), "update users set status = 'archived' where id = ?", member.ID); err != nil {
		t.Fatal(err)
	}
	guest.WithToken(token).Get("/api/v1/me").AssertUnauthorized()
	guest.WithToken("bx_unknown").Get("/api/v1/classes").AssertUnauthorized()
}

func TestTheAPIKeepsTheDesksNotesFromTheMember(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User, func(u *models.User) { u.Notes = "Paie toujours en retard" })

	res := tests.NewBrowser(client).PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "password": "password"})

	if body := res.Body; strings.Contains(body, "retard") {
		t.Fatalf("the token response shows the desk's notes: %s", body)
	}
}

func TestMembersBookAndCancelThroughTheAPI(t *testing.T) {
	client, member := apiMember(t)
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))

	client.Get("/api/v1/classes?from="+dateOf(class.StartsAt).String()).AssertOK().
		AssertJSONPath("data.0.id", float64(class.ID)).AssertJSONPath("data.0.booking", nil)

	client.PostJSON(fmt.Sprintf("/api/v1/classes/%d/bookings", class.ID), nil).AssertCreated().
		AssertJSONPath("booking.status", "booked")
	booking := bookingOf(t, client, class.ID, member.ID)

	client.Get(fmt.Sprintf("/api/v1/classes/%d", class.ID)).AssertOK().
		AssertJSONPath("booked", float64(1)).AssertJSONPath("booking.id", float64(booking.ID))
	client.Get("/api/v1/bookings").AssertOK().AssertJSONPath("data.0.class.id", float64(class.ID))

	client.PostJSON(fmt.Sprintf("/api/v1/classes/%d/bookings", class.ID), nil).AssertUnprocessable()

	client.Delete(fmt.Sprintf("/api/v1/bookings/%d", booking.ID)).AssertOK().AssertJSONPath("late", false)
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "status": models.Cancelled})
}

func TestTheAPIRefusesABookingWithTheBoxsReason(t *testing.T) {
	client, _ := apiMember(t)
	started := client.Create(factories.Class.State(factories.StartingIn(-time.Hour)))

	client.PostJSON(fmt.Sprintf("/api/v1/classes/%d/bookings", started.ID), nil).AssertUnprocessable().
		AssertJSONPath("message", "Ce cours a déjà commencé")
}

func TestMembersCannotCancelSomeoneElsesBookingThroughTheAPI(t *testing.T) {
	client, _ := apiMember(t)
	other := client.Create(factories.Subscription)
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	booking := models.Booking{ClassID: class.ID, UserID: &other.UserID, Status: models.Booked}
	if err := model.Create(client.Context(), &booking); err != nil {
		t.Fatal(err)
	}

	client.Delete(fmt.Sprintf("/api/v1/bookings/%d", booking.ID)).AssertNotFound()
	client.AssertDatabaseHas("bookings", db.Values{"id": booking.ID, "status": models.Booked})
}

func TestMembersLogTheirPerformancesThroughTheAPI(t *testing.T) {
	client, member := apiMember(t)
	squat := exercise(t, client, "Back Squat", models.ScoreLoad)
	log := func(kg int64) {
		client.PostJSON("/api/v1/performances", map[string]any{
			"exercise_id": squat.ID, "date": dateOf(time.Now()).String(), "value": kg * 1000, "reps": 1, "rx": true,
		}).AssertCreated()
	}

	log(90)
	log(100)

	client.Get(fmt.Sprintf("/api/v1/performances?exercise_id=%d", squat.ID)).AssertOK().
		AssertJSONPath("data.1.value", float64(100000)).AssertJSONPath("data.1.is_record", true)
	first, err := model.Query[models.Performance]().WhereEq("user_id", member.ID).OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Delete(fmt.Sprintf("/api/v1/performances/%d", first.ID)).AssertNoContent()
	client.AssertDatabaseCount("performances", 1)
}

var sixDigits = regexp.MustCompile(`\b\d{6}\b`)

func TestMembersSignInWithACodeSentByEmail(t *testing.T) {
	client, _ := newBox(t)
	mail := mailtest.New(client)
	member := client.Create(factories.User)
	guest := tests.NewBrowser(client)

	guest.PostJSON("/api/v1/login-codes", map[string]string{"email": member.Email, "channel": "email"}).AssertStatus(202)

	sent := mail.Sent[mails.Templated]()
	if len(sent) != 1 {
		t.Fatalf("%d emails sent, want 1", len(sent))
	}
	code := sixDigits.FindString(strings.Join(sent[0].Mailable.Paragraphs, " "))
	if code == "" {
		t.Fatalf("no code in the email: %v", sent[0].Mailable.Paragraphs)
	}
	client.AssertDatabaseMissing("sent_emails", db.Values{"body": code})

	guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "code": code}).AssertCreated()
	guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "code": code}).AssertUnprocessable()
}

func TestMembersSignInWithACodeSentByTextMessage(t *testing.T) {
	client, _ := newBox(t)
	texts := smstest.New(client)
	member := client.Create(factories.User)
	guest := tests.NewBrowser(client)

	guest.PostJSON("/api/v1/login-codes", map[string]string{"email": member.Email, "channel": "sms"}).AssertStatus(202)

	queued := texts.Queued()
	if len(queued) != 1 || queued[0].To != "+33612345678" {
		t.Fatalf("texts queued: %+v, want one to +33612345678", queued)
	}
	code := sixDigits.FindString(queued[0].Text)

	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "code": wrong}).AssertUnprocessable()
	guest.PostJSON("/api/v1/tokens", map[string]string{"email": member.Email, "code": code}).AssertCreated()
}

func TestASignInCodeRequestSaysTheSameForAnUnknownEmail(t *testing.T) {
	client, _ := newBox(t)
	mail := mailtest.New(client)

	tests.NewBrowser(client).PostJSON("/api/v1/login-codes", map[string]string{"email": "nobody@example.com", "channel": "email"}).
		AssertStatus(202)

	mail.AssertNothingSent()
	client.AssertDatabaseCount("login_codes", 0)
}

func TestTheBoxShowsItsNameAndColoursBeforeSigningIn(t *testing.T) {
	client, _ := newBox(t)

	tests.NewBrowser(client).Get("/api/v1/box").AssertOK().AssertJSONPath("name", "Ma box").
		AssertJSONPath("theme.primary", "#d8ff3e").AssertJSONPath("coaches", []any{})
}
