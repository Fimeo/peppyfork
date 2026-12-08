package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func refusedPayment(t *testing.T, client *laraveltest.Client, userID int64, failedAt time.Time) models.Payment {
	t.Helper()
	p := models.Payment{UserID: &userID, Label: "Illimité · décembre", AmountCents: 8900, Status: "failed", Method: "sepa", FailedAt: &failedAt}
	if err := model.Create(client.Context(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func remindersSent(t *testing.T, client *laraveltest.Client, userID int64) []string {
	t.Helper()
	keys, err := db.Table("sent_emails").WhereEq("user_id", userID).WhereLike("template_key", "payment_reminder_%", true).OrderBy("id").
		Pluck[string](client.Context(), "template_key")
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

func TestRefusedPaymentsAreFollowedUpOnceAtEachStep(t *testing.T) {
	client, _ := newBox(t)
	refused := time.Date(2026, 12, 1, 10, 0, 0, 0, paris())
	member := client.Create(factories.User)
	payment := refusedPayment(t, client, member.ID, refused)

	run := func(day int) int {
		client.TravelTo(time.Date(2026, 12, day, 9, 30, 0, 0, paris()))
		sent, err := actions.RunDunning(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return sent
	}
	if run(3) != 0 {
		t.Error("a reminder left before the first step")
	}
	if run(4) != 1 || run(4) != 0 || run(5) != 0 {
		t.Error("the first step was not sent exactly once")
	}
	if run(8) != 1 || run(15) != 1 || run(30) != 0 {
		t.Error("the next steps were not sent once each")
	}
	if got := remindersSent(t, client, member.ID); fmt.Sprint(got) != "[payment_reminder_1 payment_reminder_2 payment_reminder_3]" {
		t.Errorf("reminders sent %v", got)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "dunning_stage": 3})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": member.ID, "template_key": "payment_reminder_1",
		"subject": "Rappel : ton paiement de 89 € est en attente"})
}

func TestALatePaymentGetsOnlyItsLatestStepAndAPaidOneNone(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 20, 9, 30, 0, 0, paris()))
	late, paid := client.Create(factories.User), client.Create(factories.User)
	refusedPayment(t, client, late.ID, time.Date(2026, 12, 1, 10, 0, 0, 0, paris()))
	settled := refusedPayment(t, client, paid.ID, time.Date(2026, 12, 1, 10, 0, 0, 0, paris()))
	if err := model.Update(client.Context(), &settled, db.Values{"status": "paid"}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.FollowUpFailedPayments{}).AssertSucceeded()

	if got := remindersSent(t, client, late.ID); fmt.Sprint(got) != "[payment_reminder_3]" {
		t.Errorf("late payment reminders %v", got)
	}
	if got := remindersSent(t, client, paid.ID); len(got) != 0 {
		t.Errorf("a paid payment was reminded: %v", got)
	}
}

func TestARefusalAgainStartsTheFollowUpOver(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 9, 0, 0, 0, paris()))
	member := client.Create(factories.User)
	payment := refusedPayment(t, client, member.ID, time.Date(2026, 12, 1, 10, 0, 0, 0, paris()))
	if _, err := actions.RunDunning(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &payment, db.Values{"status": "pending"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &payment, db.Values{"status": "failed"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "dunning_stage": 0})
	reloaded, _ := model.Find[models.Payment](client.Context(), payment.ID)
	if reloaded.FailedAt == nil || !reloaded.FailedAt.Equal(time.Date(2026, 12, 10, 9, 0, 0, 0, paris())) {
		t.Errorf("failed_at is %v", reloaded.FailedAt)
	}
}

func TestARefusedPaymentSuspendsBookingsUntilItIsPaid(t *testing.T) {
	client, _ := newBox(t)
	setBox(t, client, db.Values{"dunning_suspend_days": 14})
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	payment := refusedPayment(t, client, member.ID, time.Now().AddDate(0, 0, -15))
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))
	other := client.Create(factories.Class.State(factories.StartingIn(54 * time.Hour)))
	me := client.ActingAs(&member)

	me.Get("/espace").AssertOK().AssertProp("membership.suspension",
		fmt.Sprintf("Tes réservations sont suspendues : le paiement de 89 € (Illimité · décembre) est refusé depuis le %d %s. Règle-le à l'accueil ou mets à jour ton moyen de paiement pour réserver de nouveau.",
			payment.FailedAt.In(paris()).Day(), []string{"", "janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}[payment.FailedAt.In(paris()).Month()]))
	me.From("/espace").Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil).AssertOK()
	client.AssertDatabaseCount("bookings", 0)

	// The front desk may still force the booking...
	manager := client.Create(factories.Manager)
	desk := client.ActingAs(&manager)
	desk.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), map[string][]string{"user_id": {fmt.Sprint(member.ID)}})
	client.AssertDatabaseCount("bookings", 0)
	desk.Post(fmt.Sprintf("/cours/%d/inscriptions", class.ID), map[string][]string{"user_id": {fmt.Sprint(member.ID)}, "force": {"true"}})
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID, "forced": true})

	// Paying lifts it...
	desk.Patch(fmt.Sprintf("/paiements/%d", payment.ID), map[string][]string{"status": {"paid"}, "method": {"card"}})
	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", other.ID), nil)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": other.ID, "user_id": member.ID, "status": models.Booked})
}

func TestARecentRefusalDoesNotSuspendBookings(t *testing.T) {
	client, _ := newBox(t)
	setBox(t, client, db.Values{"dunning_suspend_days": 14})
	sub := client.Create(factories.Subscription)
	member, _ := model.Find[models.User](client.Context(), sub.UserID)
	refusedPayment(t, client, member.ID, time.Now().AddDate(0, 0, -3))
	class := client.Create(factories.Class.State(factories.StartingIn(30 * time.Hour)))

	client.ActingAs(&member).Post(fmt.Sprintf("/espace/cours/%d/reservations", class.ID), nil)
	client.AssertDatabaseHas("bookings", db.Values{"class_id": class.ID, "user_id": member.ID})
}

func TestTheBoxSetsItsLegalDetailsAndFollowUpSteps(t *testing.T) {
	client, _ := newBox(t)
	form := map[string]any{"legal_name": "Docks SAS", "siret": "12345678900012", "vat_number": "fr12345678901", "vat_exempt": false,
		"vat_rate_services": 2000, "vat_rate_goods": 550, "dunning_suspend_days": 10,
		"dunning_steps": []map[string]any{{"days": 2, "template": "payment_reminder_1"}, {"days": 9, "template": "payment_reminder_3"}}}
	client.PutJSON("/parametres/facturation", form)
	box, _ := models.Box(client.Context())
	if box.Siret != "12345678900012" || box.VatNumber != "FR12345678901" || box.VatRateGoods != 550 || len(box.DunningSteps.V) != 2 ||
		box.DunningSteps.V[1].Days != 9 || box.DunningSuspendDays != 10 {
		t.Errorf("settings %+v", box)
	}

	form["dunning_steps"] = []map[string]any{{"days": 5, "template": "payment_reminder_1"}, {"days": 5, "template": "payment_reminder_2"}}
	client.PutJSON("/parametres/facturation", form).AssertInvalid("dunning_steps.1.days")
	form["dunning_steps"] = []map[string]any{{"days": 5, "template": "welcome"}}
	client.PutJSON("/parametres/facturation", form).AssertInvalid("dunning_steps.0.template")
	form["dunning_steps"] = []map[string]any{}
	form["siret"] = "123"
	client.PutJSON("/parametres/facturation", form).AssertInvalid("siret")
}
