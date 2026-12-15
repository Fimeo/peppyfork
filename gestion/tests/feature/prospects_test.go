package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// newPublicBox starts a box whose trial form a visitor opens without an account. The manager is
// there to hear of new prospects.
func newPublicBox(t *testing.T) (visitor, staff *laraveltest.Client, manager models.User) {
	t.Helper()
	visitor = tests.New(t)
	box := models.BoxSettings{Name: "CrossFit Test", City: "Lyon", WaitlistEnabled: true}
	if err := model.Create(tests.WithoutBox(visitor), &box); err != nil {
		t.Fatal(err)
	}
	tests.EveryFeature(t, visitor)
	manager = visitor.Create(factories.Manager)
	return visitor, visitor.ActingAs(&manager), manager
}

func trialForm(classID int64) url.Values {
	form := url.Values{
		"first_name": {"Nina"}, "last_name": {"Essai"}, "email": {"Nina@Exemple.fr"}, "phone": {"06 55 44 33 22"},
		"level": {"beginner"}, "goal": {"Reprendre le sport"}, "consent": {"1"}, "website": {""},
	}
	if classID != 0 {
		form.Set("class_id", fmt.Sprint(classID))
	}
	return form
}

func TestTheTrialFormBooksATrialForANewProspect(t *testing.T) {
	visitor, _, manager := newPublicBox(t)
	class := visitor.Create(factories.Class)

	visitor.Get("/essai").AssertOK().AssertInertia("Trial/Form").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("classes", 1).Equals("classes.0.id", class.ID).Equals("classes.0.spots_left", 12).Missing("classes.0.coach")
	})
	visitor.Post("/essai", trialForm(class.ID)).AssertRedirect("/essai").AssertFlash("trial_request", "Nina")

	member, err := model.Query[models.User]().WhereEq("email", "nina@exemple.fr").First(visitor.Context())
	if err != nil {
		t.Fatal(err)
	}
	if member.Phone != "06 55 44 33 22" || member.Role != models.Member {
		t.Fatalf("trial account = %+v", member)
	}
	booking := bookingOf(t, visitor, class.ID, member.ID)
	if booking.Kind != "trial" {
		t.Fatalf("booking kind = %s", booking.Kind)
	}
	visitor.AssertDatabaseHas("prospects", db.Values{"email": "nina@exemple.fr", "source": "form", "status": "trial_booked",
		"user_id": member.ID, "booking_id": booking.ID, "level": "beginner", "goal": "Reprendre le sport"})
	visitor.AssertDatabaseHas("sent_emails", db.Values{"to_email": "nina@exemple.fr", "template_key": "trial_request"})
	visitor.AssertDatabaseHas("sent_emails", db.Values{"to_email": manager.Email, "template_key": "new_prospect"})
	visitor.AssertDatabaseMissing("sent_emails", db.Values{"to_email": "nina@exemple.fr", "template_key": "welcome"})
}

func TestTheTrialFormWithoutAClassOnlyRecordsTheProspect(t *testing.T) {
	visitor, _, _ := newPublicBox(t)

	visitor.Post("/essai", trialForm(0)).AssertRedirect("/essai")

	visitor.AssertDatabaseHas("prospects", db.Values{"email": "nina@exemple.fr", "status": "new", "user_id": nil})
	visitor.AssertDatabaseMissing("users", db.Values{"email": "nina@exemple.fr"})
	visitor.AssertDatabaseHas("sent_emails", db.Values{"to_email": "nina@exemple.fr", "template_key": "trial_request"})
}

func TestTheTrialFormRefusesAFullClass(t *testing.T) {
	visitor, _, _ := newPublicBox(t)
	full := visitor.Create(factories.Class.State(factories.Capacity(1)))
	taken := visitor.Create(factories.User)
	if err := model.Create(visitor.Context(), &models.Booking{ClassID: full.ID, UserID: &taken.ID, Kind: "member", Status: models.Booked}); err != nil {
		t.Fatal(err)
	}

	visitor.Get("/essai").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("classes", 0) })
	visitor.Post("/essai", trialForm(full.ID)).AssertInvalid("class_id")

	visitor.AssertDatabaseCount("prospects", 0)
	visitor.AssertDatabaseMissing("users", db.Values{"email": "nina@exemple.fr"})
}

func TestTheTrialFormOnlyOffersClassesOpenToTrials(t *testing.T) {
	visitor, _, _ := newPublicBox(t)
	closed := visitor.Create(factories.ClassType.State(func(_ *factory.Faker, ct *models.ClassType) {
		ct.Name, ct.OpenToTrials = "Open Box", false
	}))
	open := visitor.Create(factories.Class.For("class_type", closed))
	soon := visitor.Create(factories.Class.State(factories.StartingIn(30 * time.Minute)))

	visitor.Get("/essai").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("classes", 0) })
	visitor.Post("/essai", trialForm(open.ID)).AssertInvalid("class_id")
	visitor.Post("/essai", trialForm(soon.ID)).AssertInvalid("class_id")

	visitor.AssertDatabaseCount("prospects", 0)
}

func TestTheTrialFormNeedsConsentAndAPhone(t *testing.T) {
	visitor, _, _ := newPublicBox(t)
	form := trialForm(0)
	form.Del("consent")
	form.Del("phone")

	visitor.Post("/essai", form).AssertInvalid("consent", "phone")

	visitor.AssertDatabaseCount("prospects", 0)
}

func TestTheTrialFormDropsRobotsSilently(t *testing.T) {
	visitor, _, _ := newPublicBox(t)
	form := trialForm(0)
	form.Set("website", "https://spam.example")

	visitor.Post("/essai", form).AssertRedirect("/essai")

	visitor.AssertDatabaseCount("prospects", 0)
	visitor.AssertDatabaseCount("sent_emails", 0)
}

func TestTheTrialFormIsRateLimitedPerConnection(t *testing.T) {
	visitor, _, _ := newPublicBox(t)

	for i := range 5 {
		form := trialForm(0)
		form.Set("email", fmt.Sprintf("nina%d@exemple.fr", i))
		visitor.Post("/essai", form).AssertRedirect("/essai")
	}
	visitor.Post("/essai", trialForm(0)).AssertInvalid("email")
	visitor.AssertDatabaseCount("prospects", 5)

	visitor.WithIP("203.0.113.9").Post("/essai", trialForm(0)).AssertRedirect("/essai")
	visitor.AssertDatabaseCount("prospects", 6)
}

func TestTheTrialFormNeverChangesAnExistingAccount(t *testing.T) {
	visitor, _, _ := newPublicBox(t)
	member := visitor.Create(factories.User.State(func(_ *factory.Faker, u *models.User) {
		u.Email, u.FirstName, u.Phone = "nina@exemple.fr", "Vraie Nina", "07 00 00 00 00"
	}))
	class := visitor.Create(factories.Class)

	visitor.Post("/essai", trialForm(class.ID)).AssertRedirect("/essai")

	visitor.AssertDatabaseHas("users", db.Values{"id": member.ID, "first_name": "Vraie Nina", "phone": "07 00 00 00 00"})
	visitor.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "kind": "trial"})
	visitor.AssertDatabaseHas("prospects", db.Values{"email": "nina@exemple.fr", "user_id": member.ID, "status": "trial_booked"})
}

func TestTheTeamFollowsProspectsAlongThePipeline(t *testing.T) {
	_, staff, manager := newPublicBox(t)
	today := date.Today(staff.Context()).String()

	staff.Post("/prospects", url.Values{
		"first_name": {"Paul"}, "last_name": {"Accueil"}, "phone": {"06 01 02 03 04"}, "source": {"desk"}, "status": {"new"},
		"next_follow_up": {today}, "assigned_to_id": {fmt.Sprint(manager.ID)}, "notes": {"Passé à l'accueil samedi"},
	}).AssertFlash("toast", "Prospect ajouté : Paul Accueil")
	prospect, err := model.Query[models.Prospect]().WhereEq("first_name", "Paul").First(staff.Context())
	if err != nil {
		t.Fatal(err)
	}
	staff.Create(factories.Prospect.State(func(_ *factory.Faker, p *models.Prospect) { p.Status = models.ProspectLost }))

	staff.Get("/prospects").AssertOK().AssertInertia("Prospects/Index").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("prospects.data", 1).Count("due", 1).Equals("due.0.id", prospect.ID).
			Equals("counts.new", 1).Equals("counts.lost", 1).Equals("counts.tous", 2)
	})
	staff.Get("/prospects?statut=lost").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("prospects.data", 1) })

	update := url.Values{"first_name": {"Paul"}, "phone": {"06 01 02 03 04"}, "source": {"desk"}, "status": {"lost"}}
	staff.Put(fmt.Sprintf("/prospects/%d", prospect.ID), update).AssertInvalid("lost_reason")
	update.Set("lost_reason", "Trop loin de chez lui")
	staff.Put(fmt.Sprintf("/prospects/%d", prospect.ID), update)

	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "status": "lost", "lost_reason": "Trop loin de chez lui", "next_follow_up": nil})
}

func TestAProspectsTrialMovesItToTrialDoneOnceAttended(t *testing.T) {
	_, staff, _ := newPublicBox(t)
	prospect := staff.Create(factories.Prospect.State(func(_ *factory.Faker, p *models.Prospect) { p.Source = models.SourceSocial }))
	class := staff.Create(factories.Class)

	staff.Post(fmt.Sprintf("/prospects/%d/essai", prospect.ID), url.Values{"class_id": {fmt.Sprint(class.ID)}}).
		AssertFlash("toast", "Séance d'essai réservée pour "+prospect.Name())
	fresh, _ := model.Find[models.Prospect](staff.Context(), prospect.ID)
	if fresh.Status != models.ProspectTrialBooked || fresh.UserID == nil || fresh.BookingID == nil {
		t.Fatalf("prospect after booking = %+v", fresh)
	}

	staff.Patch(fmt.Sprintf("/inscriptions/%d", *fresh.BookingID), url.Values{"attendance": {"present"}})

	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "status": "trial_done"})
}

func TestATrialBookedAtTheDeskOpensAProspect(t *testing.T) {
	_, staff, _ := newPublicBox(t)
	class := staff.Create(factories.Class)

	staff.Post(fmt.Sprintf("/cours/%d/invites", class.ID), url.Values{
		"kind": {"trial"}, "first_name": {"Lou"}, "last_name": {"Passage"}, "email": {"lou@passage.fr"}, "phone": {"06 11 22 33 44"}, "method": {"free"},
	})

	staff.AssertDatabaseHas("prospects", db.Values{"email": "lou@passage.fr", "source": "desk", "status": "trial_booked"})
}

func TestAFirstFormulaConvertsTheProspect(t *testing.T) {
	_, staff, _ := newPublicBox(t)
	member := staff.Create(factories.User)
	prospect := staff.Create(factories.Prospect.State(func(_ *factory.Faker, p *models.Prospect) {
		p.Status, p.UserID = models.ProspectTrialDone, &member.ID
	}))
	trial := staff.Create(factories.Offer.State(func(_ *factory.Faker, o *models.Offer) { o.Name, o.Kind = "Essai", models.Trial }))
	offer := staff.Create(factories.Offer)
	start := date.Today(staff.Context()).String()

	subscribe(staff, member, trial, start, "free")
	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "status": "trial_done"})

	subscribe(staff, member, offer, start, "card")
	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "status": "converted"})
}

func TestTheDeskOpensAProspectsAccountToGiveThemAFormula(t *testing.T) {
	_, staff, _ := newPublicBox(t)
	prospect := staff.Create(factories.Prospect)

	staff.Post(fmt.Sprintf("/prospects/%d/compte", prospect.ID), nil)

	member, err := model.Query[models.User]().WhereEq("email", prospect.Email).First(staff.Context())
	if err != nil {
		t.Fatal(err)
	}
	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "user_id": member.ID})
}

func TestTheDemoBoxHasAProspectPipeline(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")

	client.AssertDatabaseHas("prospects", db.Values{"status": "converted"})
	client.AssertDatabaseHas("prospects", db.Values{"email": "margot.lemaire@exemple.fr", "status": "new"})
	client.AssertDatabaseHas("class_types", db.Values{"name": "Open Box", "open_to_trials": false})
	if n, err := model.Query[models.Prospect]().WhereNotNull("booking_id").Count(client.Context()); err != nil || n == 0 {
		t.Fatalf("demo prospects with a trial = %d, %v", n, err)
	}
}

func TestCoachesReadProspectsButOnlyManagersChangeThem(t *testing.T) {
	visitor, staff, _ := newPublicBox(t)
	prospect := staff.Create(factories.Prospect)
	coach := staff.Create(factories.Coach)
	member := staff.Create(factories.User)
	form := url.Values{"first_name": {"X"}, "phone": {"06 01 02 03 04"}, "source": {"desk"}, "status": {"new"}}

	visitor.Get("/prospects").AssertRedirect("/connexion")
	visitor.ActingAs(&member).Get("/prospects").AssertRedirect("/espace")

	asCoach := visitor.ActingAs(&coach)
	asCoach.Get("/prospects").AssertOK().AssertInertia("Prospects/Index")
	asCoach.Post("/prospects", form).AssertForbidden()
	asCoach.Put(fmt.Sprintf("/prospects/%d", prospect.ID), form).AssertForbidden()
	asCoach.Post(fmt.Sprintf("/prospects/%d/compte", prospect.ID), nil).AssertForbidden()
	asCoach.Delete(fmt.Sprintf("/prospects/%d", prospect.ID)).AssertForbidden()

	staff.AssertDatabaseHas("prospects", db.Values{"id": prospect.ID, "first_name": prospect.FirstName})
}
