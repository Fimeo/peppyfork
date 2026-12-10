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
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func sentCount(t *testing.T, client *laraveltest.Client, key string) int {
	t.Helper()
	n, err := model.Query[models.SentEmail]().WhereEq("template_key", key).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func archive(t *testing.T, client *laraveltest.Client, userID int64) {
	t.Helper()
	if _, err := db.Table("users").WhereEq("id", userID).Update(client.Context(), db.Values{"status": "archived"}); err != nil {
		t.Fatal(err)
	}
}

func endingIn(days int) func(*factory.Faker, *models.Subscription) {
	return func(fake *factory.Faker, s *models.Subscription) {
		end := date.Of(fake.Now()).AddDays(days)
		s.EndDate = &end
	}
}

func reminderRule(t *testing.T, client *laraveltest.Client, rule models.ReminderRule) models.ReminderRule {
	t.Helper()
	rule.Name, rule.Active = "Relance", true
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}
	return rule
}

func TestATurnedOffNotificationIsNotSent(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if _, err := db.Table("box_settings").Update(client.Context(), db.Values{
		"notifications": db.NewJSON(models.Notifications{BookingCancelled: true}),
	}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}

	if err := actions.Notify(client.Context(), "booking_confirmed", member, map[string]string{"cours": "WOD"}); err != nil {
		t.Fatal(err)
	}
	if err := actions.Notify(client.Context(), "booking_cancelled", member, map[string]string{"cours": "WOD"}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("sent_emails", db.Values{"template_key": "booking_confirmed"})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": member.ID, "template_key": "booking_cancelled"})
}

func TestEveryTestEmailIsFilledInWithoutRawVariables(t *testing.T) {
	client, manager := newBox(t)
	client.Get("/emails").AssertOK()

	for _, tpl := range actions.DefaultTemplates {
		client.Post("/emails/test", url.Values{"key": {tpl.Key}})
	}

	sent, err := model.Query[models.SentEmail]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(sent) != len(actions.DefaultTemplates) {
		t.Fatalf("%d test emails recorded, want %d", len(sent), len(actions.DefaultTemplates))
	}
	for _, e := range sent {
		body := strings.NewReplacer("{{mot_de_passe}}", "", "{{code}}", "").Replace(e.Body)
		if strings.Contains(e.Subject+body, "{{") {
			t.Errorf("the %s test email keeps a raw variable: %q / %q", e.TemplateKey, e.Subject, e.Body)
		}
		if e.ToEmail != manager.Email {
			t.Errorf("the %s test email went to %s", e.TemplateKey, e.ToEmail)
		}
	}
	client.AssertDatabaseHas("sent_emails", db.Values{"template_key": "class_cancelled",
		"body": "Bonjour " + manager.FirstName + ",\n\nLe cours CrossFit du lundi 12 janvier à 18h00 est annulé. Coach malade.\n\nTa séance t'a été recréditée. Désolé pour ce changement !"})
}

func TestAReminderWhoseEmailExpectsOtherValuesLeavesNoRawVariable(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription.State(endingIn(3)))
	rule := reminderRule(t, client, models.ReminderRule{Kind: models.Expiring, Days: 7, CooldownDays: 30, TemplateKey: "reminder_inactive"})

	if _, err := actions.RunReminder(client.Context(), rule); err != nil {
		t.Fatal(err)
	}

	email, err := model.Query[models.SentEmail]().WhereEq("user_id", sub.UserID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(email.Subject+email.Body, "{{") {
		t.Errorf("the reminder keeps a raw variable: %q", email.Body)
	}
}

func TestRemindersLeaveArchivedMembersAlone(t *testing.T) {
	client, _ := newBox(t)
	kept := client.Create(factories.Subscription.State(endingIn(3)))
	gone := client.Create(factories.Subscription.State(endingIn(3)))
	archive(t, client, gone.UserID)
	rule := reminderRule(t, client, models.ReminderRule{Kind: models.Expiring, Days: 7, CooldownDays: 30, TemplateKey: "subscription_expiring"})

	sent, err := actions.RunReminder(client.Context(), rule)
	if err != nil {
		t.Fatal(err)
	}
	if sent != 1 {
		t.Errorf("sent %d reminders, want 1", sent)
	}
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": kept.UserID})
	client.AssertDatabaseMissing("sent_emails", db.Values{"user_id": gone.UserID})
}

func TestARuleWithoutCooldownRemindsAMemberAtMostOnceADay(t *testing.T) {
	client, _ := newBox(t)
	client.Create(factories.Subscription)
	rule := reminderRule(t, client, models.ReminderRule{Kind: models.Inactive, Days: 14, TemplateKey: "reminder_inactive"})

	for i, want := range []int{1, 0} {
		sent, err := actions.RunReminder(client.Context(), rule)
		if err != nil {
			t.Fatal(err)
		}
		if sent != want {
			t.Fatalf("run %d sent %d reminders, want %d", i+1, sent, want)
		}
	}

	client.TravelTo(date.Now(client.Context()).Add(25 * time.Hour))
	if sent, err := actions.RunReminder(client.Context(), rule); err != nil || sent != 1 {
		t.Errorf("the next day sent %d reminders (%v), want 1", sent, err)
	}
}

func TestACampaignSkipsArchivedMembersAndFollowsItsSegment(t *testing.T) {
	client, _ := newBox(t)
	active := client.Create(factories.Subscription)
	archived := client.Create(factories.Subscription)
	archive(t, client, archived.UserID)
	late := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.Status = models.PastDue }))

	client.Post("/emails/campagnes", url.Values{"segment": {"past_due"}, "subject": {"Impayé"}, "message": {"Merci de régulariser."}}).
		AssertFlash("toast", "E-mail envoyé à 1 personne(s)")
	client.Post("/emails/campagnes", url.Values{"segment": {"active"}, "subject": {"Fermeture"}, "message": {"La box ferme lundi."}}).
		AssertFlash("toast", "E-mail envoyé à 2 personne(s)")

	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": late.UserID, "subject": "Impayé"})
	client.AssertDatabaseMissing("sent_emails", db.Values{"user_id": active.UserID, "subject": "Impayé"})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": active.UserID, "subject": "Fermeture"})
	client.AssertDatabaseMissing("sent_emails", db.Values{"user_id": archived.UserID})
}

func TestAFeedPostIsEmailedOnceEvenWhenPublishedAgain(t *testing.T) {
	client, _ := newBox(t)
	client.Create(factories.Subscription)
	post := url.Values{"title": {"Compétition"}, "body": {"Inscriptions ouvertes"}, "published": {"true"}, "notify_members": {"true"},
		"audience": {"all"}}

	client.Post("/feed", post)
	if n := sentCount(t, client, "new_feed_post"); n != 1 {
		t.Fatalf("the post was emailed %d times, want 1", n)
	}
	created, err := model.Query[models.FeedPost]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/feed/%d", created.ID)
	post.Set("published", "false")
	client.Put(path, post)
	post.Set("published", "true")
	client.Put(path, post)
	if err := (jobs.BroadcastFeedPost{PostID: created.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	if n := sentCount(t, client, "new_feed_post"); n != 1 {
		t.Errorf("the post was emailed %d times, want 1", n)
	}
}

func TestAPostUnpublishedBeforeItsBroadcastIsNotEmailed(t *testing.T) {
	client, _ := newBox(t)
	client.Create(factories.Subscription)
	post := models.FeedPost{Title: "Oups", Body: "Brouillon", Published: false, NotifyMembers: true}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.BroadcastFeedPost{PostID: post.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("sent_emails", db.Values{"template_key": "new_feed_post"})
}

func settingsForm(name string) url.Values {
	return url.Values{
		"name": {name}, "timezone": {"Europe/Paris"}, "booking_window_days": {"14"}, "cancellation_hours": {"4"},
		"booking_closes_minutes": {"0"}, "wod_reveal": {"day_before"}, "planning_publication": {"rolling"},
		"planning_visible_days": {"28"}, "planning_publish_weekday": {"7"}, "planning_publish_time": {"18:00"},
		"billing_anchor": {models.AnchorAnniversary}, "notifications[welcome]": {"1"}, "notifications[class_moved]": {"0"},
		"checkin_qr": {"1"}, "checkin_radius_m": {"150"}, "checkin_opens_minutes": {"30"}, "checkin_closes_minutes": {"15"},
	}
}

func TestSavingTheSettingsRefreshesTheCachedBox(t *testing.T) {
	client, _ := newBox(t)
	if _, err := models.Box(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Post("/parametres", settingsForm("CrossFit Renommée")).AssertFlash("toast", "Paramètres de la box enregistrés")

	box, err := models.Box(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if box.Name != "CrossFit Renommée" || !box.Notifications.V.Welcome || box.Notifications.V.ClassMoved {
		t.Errorf("the cached box was not refreshed: %q %+v", box.Name, box.Notifications.V)
	}
}

func TestAnSVGLogoIsRefused(t *testing.T) {
	client, _ := newBox(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)

	client.Upload("/parametres", settingsForm("CrossFit Test"), webtest.File{Field: "logo", Name: "logo.svg", Content: svg}).
		AssertInvalid("logo")
}

func TestTheDashboardCountsOnlyActiveMembers(t *testing.T) {
	client, _ := newBox(t)
	client.Create(factories.Subscription)
	archived := client.Create(factories.Subscription)
	archive(t, client, archived.UserID)

	client.Get("/").AssertInertia("Dashboard").AssertProp("stats.active_members", 1)
}

func TestExpiringSubscriptionsAreWarnedOnceWhenTheJobRunsTwice(t *testing.T) {
	client, _ := newBox(t)
	end := date.Today(client.Context()).AddDays(7)
	client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.EndDate = &end }))
	archived := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) { s.EndDate = &end }))
	archive(t, client, archived.UserID)

	for range 2 {
		if err := actions.ExpireSubscriptions(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	if n := sentCount(t, client, "subscription_expiring"); n != 1 {
		t.Errorf("%d expiry warnings sent, want 1", n)
	}
}

func turnOff(t *testing.T, client *laraveltest.Client, key string) {
	t.Helper()
	if err := actions.EnsureTemplates(client.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("email_templates").WhereEq("key", key).Update(client.Context(), db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}
}

func TestEmailsSentByHandAreRefusedWhenTheirTemplateIsOff(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription.State(func(_ *factory.Faker, s *models.Subscription) {
		s.Status, s.PaymentMethod = models.PastDue, models.PayOnline
	}))
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	rule := reminderRule(t, client, models.ReminderRule{Kind: models.Inactive, Days: 14, TemplateKey: "reminder_inactive"})
	for _, key := range []string{"message", "reminder_inactive", "password_reset", "payment_link"} {
		turnOff(t, client, key)
	}
	off := func(label string) string {
		return "Le modèle « " + label + " » est désactivé : active-le dans E-mails & relances pour l'envoyer."
	}

	client.Post("/emails/test", url.Values{"key": {"reminder_inactive"}}).AssertFlash("error", off("Relance : absence prolongée"))
	client.Post("/emails/campagnes", url.Values{"segment": {"past_due"}, "subject": {"Impayé"}, "message": {"Merci de régulariser."}}).
		AssertFlash("error", off("Message libre (e-mails envoyés à la main)"))
	client.Post(fmt.Sprintf("/adherents/%d/emails", member.ID), url.Values{"subject": {"Coucou"}, "message": {"À lundi !"}}).
		AssertFlash("error", off("Message libre (e-mails envoyés à la main)"))
	client.Post(fmt.Sprintf("/relances/%d/envoi", rule.ID), nil).AssertFlash("error", off("Relance : absence prolongée"))
	client.Post(fmt.Sprintf("/adherents/%d/mot-de-passe", member.ID), nil).AssertFlash("error", off("Nouveau mot de passe"))
	client.Post(fmt.Sprintf("/abonnements/%d/lien-paiement", sub.ID), url.Values{}).AssertFlash("error", off("Lien de paiement"))

	if n, err := model.Query[models.SentEmail]().Count(client.Context()); err != nil || n != 0 {
		t.Errorf("%d emails recorded (%v), want none", n, err)
	}
	client.AssertDatabaseMissing("reminder_logs", db.Values{"reminder_rule_id": rule.ID})
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "password": member.Password})
}

func TestATestEmailIgnoresTheBoxNotificationSwitches(t *testing.T) {
	client, manager := newBox(t)
	if _, err := db.Table("box_settings").Update(client.Context(), db.Values{"notifications": db.NewJSON(models.Notifications{})}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := actions.EnsureTemplates(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Post("/emails/test", url.Values{"key": {"booking_confirmed"}}).AssertFlash("toast", "E-mail de test envoyé à "+manager.Email)
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": manager.ID, "template_key": "booking_confirmed"})

	member := client.Create(factories.User)
	if err := actions.Notify(client.Context(), "booking_confirmed", member, nil); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("sent_emails", db.Values{"user_id": member.ID})
}

func TestAutomaticEmailsStillSkipATurnedOffTemplateSilently(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	turnOff(t, client, "booking_confirmed")

	if err := actions.Notify(client.Context(), "booking_confirmed", member, map[string]string{"cours": "WOD"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("sent_emails", db.Values{"user_id": member.ID})
}
