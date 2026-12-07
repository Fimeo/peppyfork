package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestManagersCreateAMemberAccountAndSendTheWelcomeEmail(t *testing.T) {
	client, _ := newBox(t)
	queued := queuetest.New(client)

	client.Post("/adherents", url.Values{
		"first_name": {"Zoé"}, "last_name": {"Martin"}, "email": {"zoe@exemple.fr"},
		"phone": {"06 11 22 33 44"}, "address": {"5 rue du Port"}, "zip": {"69002"}, "city": {"Lyon"}, "send_welcome": {"true"},
	})

	client.AssertDatabaseHas("users", db.Values{"email": "zoe@exemple.fr", "role": models.Member, "city": "Lyon"})
	client.AssertDatabaseHas("sent_emails", db.Values{"to_email": "zoe@exemple.fr", "template_key": "welcome"})
	queued.AssertPushed(func(job queuetest.Job[actions.SendEmailJob]) bool { return true })
}

func TestAnInvalidIBANIsRefused(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	path := fmt.Sprintf("/adherents/%d/iban", member.ID)

	client.Put(path, url.Values{"iban": {"FR76 3000 6000 0112 3456 7890 188"}, "holder": {"Zoé Martin"}}).AssertInvalid("iban")

	client.Put(path, url.Values{"iban": {"FR76 3000 6000 0112 3456 7890 189"}, "holder": {"Zoé Martin"}})
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "iban_last4": "0189"})
}

func TestTheDemoCheckoutActivatesAStripeSubscription(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	offer := client.Create(factories.Offer)

	client.Post(fmt.Sprintf("/adherents/%d/abonnements", member.ID), url.Values{
		"offer_id": {fmt.Sprint(offer.ID)}, "start_date": {"2026-12-01"}, "payment_method": {"stripe"}, "send_link": {"true"},
	})
	sub, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sub.Status != models.Pending {
		t.Fatalf("subscription is %q before payment, want pending", sub.Status)
	}

	client.Post(fmt.Sprintf("/paiement-demo/%d", sub.ID), url.Values{}).AssertForbidden()
	link, err := url.Parse(sub.StripeCheckoutURL)
	if err != nil {
		t.Fatal(err)
	}
	client.Post(link.RequestURI(), url.Values{}).AssertRedirect("/paiement-merci")

	client.AssertDatabaseHas("subscriptions", db.Values{"id": sub.ID, "status": models.Active})
	client.AssertDatabaseHas("payments", db.Values{"subscription_id": sub.ID, "status": "paid"})
}
