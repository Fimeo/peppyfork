package feature_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func invoicesOf(t *testing.T, client *laraveltest.Client, kind string) []models.Invoice {
	t.Helper()
	invoices, err := model.Query[models.Invoice]().WhereEq("kind", kind).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return invoices
}

func setBox(t *testing.T, client *laraveltest.Client, values db.Values) {
	t.Helper()
	if _, err := db.Table("box_settings").Update(client.Context(), values); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestEveryPaidPaymentGetsTheNextInvoiceNumberWithoutGaps(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	member := client.Create(factories.User)

	pay := func(status string) {
		client.From("/paiements").Post("/paiements", map[string][]string{"user_id": {fmt.Sprint(member.ID)}, "label": {"Coaching privé"},
			"amount_cents": {"4000"}, "method": {"card"}, "status": {status}}).AssertRedirectBackWithoutErrors()
	}
	pay("paid")
	pay("pending")
	pay("paid")
	if got := invoicesOf(t, client, models.InvoiceKind); len(got) != 2 || got[0].Number != "F-2026-00001" || got[1].Number != "F-2026-00002" {
		t.Fatalf("invoices %+v, want F-2026-00001 and F-2026-00002", got)
	}

	pending, err := model.Query[models.Payment]().WhereEq("status", "pending").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Patch(fmt.Sprintf("/paiements/%d", pending.ID), map[string][]string{"status": {"paid"}, "method": {"cash"}})
	client.AssertDatabaseHas("invoices", db.Values{"payment_id": pending.ID, "number": "F-2026-00003", "payment_method": "cash",
		"customer_name": member.Name(), "total_incl_cents": 4000})

	// A payment marked paid twice keeps its one invoice...
	client.Patch(fmt.Sprintf("/paiements/%d", pending.ID), map[string][]string{"status": {"paid"}})
	client.AssertDatabaseCount("invoices", 3)

	// A new year starts again from 1...
	client.TravelTo(time.Date(2027, 1, 2, 10, 0, 0, 0, paris()))
	pay("paid")
	client.AssertDatabaseHas("invoices", db.Values{"number": "F-2027-00001"})
}

func TestARolledBackInvoiceGivesItsNumberBack(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	failed := errors.New("stop")
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if err := model.Create(ctx, &models.Payment{Label: "Annulé", AmountCents: 1000, Status: "paid", Method: "cash"}); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Payment{Label: "Gardé", AmountCents: 1000, Status: "paid", Method: "cash"}); err != nil {
		t.Fatal(err)
	}
	if got := invoicesOf(t, client, models.InvoiceKind); len(got) != 1 || got[0].Number != "F-2026-00001" {
		t.Fatalf("invoices %+v, want only F-2026-00001", got)
	}
}

func TestInvoiceNumbersCountPerBox(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	other := models.BoxSettings{Name: "Autre box"}
	if err := model.Create(tests.WithoutBox(client), &other); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(tests.InBox(client, other.ID).Context(), `insert into invoice_sequences (box_id, kind, year, last_number, created_at, updated_at)
		values (?, 'invoice', 2026, 41, now(), now())`, other.ID); err != nil {
		t.Fatal(err)
	}

	if err := model.Create(client.Context(), &models.Payment{Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}); err != nil {
		t.Fatal(err)
	}

	box, _ := models.Box(client.Context())
	client.AssertDatabaseHas("invoices", db.Values{"box_id": box.ID, "number": "F-2026-00001"})
	tests.InBox(client, other.ID).AssertDatabaseHas("invoice_sequences", db.Values{"box_id": other.ID, "last_number": 41})
}

func TestAnIssuedInvoiceCannotChange(t *testing.T) {
	client, _ := newBox(t)
	if err := model.Create(client.Context(), &models.Payment{Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}); err != nil {
		t.Fatal(err)
	}
	inv := invoicesOf(t, client, models.InvoiceKind)[0]

	if err := model.Update(client.Context(), &inv, db.Values{"total_incl_cents": 1}); !errors.Is(err, models.ErrInvoiceFrozen) {
		t.Errorf("updating an invoice gave %v", err)
	}
	if err := model.Delete(client.Context(), &inv); !errors.Is(err, models.ErrInvoiceFrozen) {
		t.Errorf("deleting an invoice gave %v", err)
	}
	// Even a raw statement is refused by the database...
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update invoices set customer_name = 'X' where id = ?", inv.ID)
		return err
	})
	if err == nil {
		t.Error("the database let an invoice change")
	}
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "total_incl_cents": 2000})
}

func TestInvoicesDetailTheVatOfEachLine(t *testing.T) {
	client, _ := newBox(t)
	setBox(t, client, db.Values{"vat_rate_goods": 550, "vat_rate_services": 2000, "legal_name": "Docks Fitness SAS",
		"siret": "12345678900012", "vat_number": "FR12345678901"})
	shaker := client.Create(factories.Product)
	towel := client.Create(factories.Product.State(func(_ *factory.Faker, p *models.Product) {
		p.Name, p.PriceCents, p.TrackStock = "Serviette", 500, false
	}))
	client.PostJSON("/ventes", map[string]any{"lines": []map[string]any{
		{"product_id": shaker.ID, "quantity": 2}, {"product_id": towel.ID, "quantity": 1},
	}, "payment_method": "card", "customer_name": "Julien"})

	sale := invoicesOf(t, client, models.InvoiceKind)[0]
	if sale.TotalInclCents != 2900 || sale.TotalExclCents != 2275+474 || sale.TotalVatCents != 125+26 {
		t.Errorf("sale totals %d HT + %d TVA = %d TTC", sale.TotalExclCents, sale.TotalVatCents, sale.TotalInclCents)
	}
	if l := sale.Lines.V[0]; l.Label != "Shaker" || l.Quantity != 2 || l.VatRate != 550 || l.TotalExclCents != 2275 {
		t.Errorf("first line %+v", l)
	}
	if sale.CustomerName != "Julien" || sale.Seller.V.Siret != "12345678900012" || sale.Seller.V.LegalName != "Docks Fitness SAS" {
		t.Errorf("invoice parties %q, %+v", sale.CustomerName, sale.Seller.V)
	}

	member := client.Create(factories.User)
	offer := client.Create(factories.Offer.State(func(_ *factory.Faker, o *models.Offer) { o.RegistrationFeeCents = 3000 }))
	client.PostJSON(fmt.Sprintf("/adherents/%d/abonnements", member.ID), map[string]any{
		"offer_id": offer.ID, "start_date": "2026-12-01", "payment_method": "card", "paid_now": true,
	})
	sub := invoicesOf(t, client, models.InvoiceKind)[1]
	if len(sub.Lines.V) != 2 || sub.Lines.V[0].Label != "Illimité" || sub.Lines.V[1].Label != "Frais d'inscription" {
		t.Fatalf("subscription lines %+v", sub.Lines.V)
	}
	if sub.TotalInclCents != 11900 || sub.TotalExclCents != 7417+2500 || sub.TotalVatCents != 1483+500 {
		t.Errorf("subscription totals %d HT + %d TVA = %d TTC", sub.TotalExclCents, sub.TotalVatCents, sub.TotalInclCents)
	}

	client.Get(fmt.Sprintf("/factures/%d", sub.ID)).AssertOK().AssertDownload("Facture " + sub.Number + ".pdf").
		AssertSee("%PDF-1.4").AssertSee("SIRET : 12345678900012").AssertSee("TVA 20 %")
}

func TestABoxWithoutVatSaysSoOnItsInvoices(t *testing.T) {
	client, _ := newBox(t)
	setBox(t, client, db.Values{"vat_exempt": true})
	if err := model.Create(client.Context(), &models.Payment{Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}); err != nil {
		t.Fatal(err)
	}
	inv := invoicesOf(t, client, models.InvoiceKind)[0]
	if inv.TotalVatCents != 0 || inv.TotalExclCents != 2000 {
		t.Errorf("totals %d HT + %d TVA", inv.TotalExclCents, inv.TotalVatCents)
	}
	client.Get(fmt.Sprintf("/factures/%d", inv.ID)).AssertOK().AssertSee(models.VatExemptMention)
}

func TestCancellingASaleIssuesACreditNoteForItsInvoice(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	shaker := client.Create(factories.Product)
	client.PostJSON("/ventes", map[string]any{"lines": []map[string]any{{"product_id": shaker.ID, "quantity": 1}},
		"payment_method": "card", "customer_name": "Julien"})
	sale, err := model.Query[models.Sale]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	invoice := invoicesOf(t, client, models.InvoiceKind)[0]

	client.Post(fmt.Sprintf("/ventes/%d/annulation", sale.ID), nil)

	client.AssertDatabaseHas("invoices", db.Values{"kind": models.CreditNoteKind, "number": "A-2026-00001",
		"credited_invoice_id": invoice.ID, "total_incl_cents": 1200, "customer_name": "Julien"})
	client.AssertDatabaseHas("payments", db.Values{"sale_id": sale.ID, "status": "refunded"})
}

func TestAPaymentCanBeRefundedInPartsWithCreditNotes(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	payment := models.Payment{Label: "Carte 10 séances", AmountCents: 18000, Status: "paid", Method: "card"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	refund := func(cents int64) *webtest.Response {
		return client.Post(fmt.Sprintf("/paiements/%d/remboursements", payment.ID),
			map[string][]string{"amount_cents": {fmt.Sprint(cents)}, "reason": {"Blessure"}})
	}

	refund(5000).AssertFlash("toast", "Remboursement enregistré : avoir A-2026-00001")
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "paid"})
	refund(15000).AssertFlash("error", "Il reste 130 € à rembourser sur la facture F-2026-00001")
	refund(13000).AssertFlash("toast", "Remboursement enregistré : avoir A-2026-00002")
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "refunded"})

	notes := invoicesOf(t, client, models.CreditNoteKind)
	if len(notes) != 2 || notes[0].TotalInclCents != 5000 || notes[1].TotalInclCents != 13000 || notes[0].Reason != "Blessure" {
		t.Fatalf("credit notes %+v", notes)
	}
	refund(100).AssertFlash("error", "Seul un paiement encaissé peut être remboursé")
}

func TestARefundedPaymentMarkedByHandGetsACreditNote(t *testing.T) {
	client, _ := newBox(t)
	payment := models.Payment{Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	client.Patch(fmt.Sprintf("/paiements/%d", payment.ID), map[string][]string{"status": {"refunded"}})
	client.AssertDatabaseHas("invoices", db.Values{"kind": models.CreditNoteKind, "payment_id": payment.ID,
		"total_incl_cents": 2000, "reason": "Remboursement"})

	// Paid again, it is invoiced again under a new number...
	client.Patch(fmt.Sprintf("/paiements/%d", payment.ID), map[string][]string{"status": {"paid"}})
	if got := invoicesOf(t, client, models.InvoiceKind); len(got) != 2 {
		t.Fatalf("%d invoices, want 2", len(got))
	}
}

func TestMembersSeeOnlyTheirOwnInvoices(t *testing.T) {
	client, _ := newBox(t)
	me, other := client.Create(factories.User), client.Create(factories.User)
	for _, id := range []int64{me.ID, other.ID} {
		if err := model.Create(client.Context(), &models.Payment{UserID: &id, Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}); err != nil {
			t.Fatal(err)
		}
	}
	mine, err := model.Query[models.Invoice]().WhereEq("user_id", me.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := model.Query[models.Invoice]().WhereEq("user_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	member := client.ActingAs(&me)
	member.Get("/espace/factures").AssertOK().AssertInertia("MySpace/Invoices").
		AssertProp("invoices.0.number", mine.Number).AssertPropMissing("invoices.1")
	member.Get(fmt.Sprintf("/espace/factures/%d", mine.ID)).AssertOK().AssertDownload(mine.FileName())
	member.Get(fmt.Sprintf("/espace/factures/%d", theirs.ID)).AssertNotFound()
	member.Get(fmt.Sprintf("/factures/%d", mine.ID)).AssertInertia("MySpace/Planning")
}

func TestAnInvoiceCanBeEmailedWithItsPDF(t *testing.T) {
	client, _ := newBox(t)
	member := client.Create(factories.User)
	if err := model.Create(client.Context(), &models.Payment{UserID: &member.ID, Label: "Drop-in", AmountCents: 2000, Status: "paid", Method: "card"}); err != nil {
		t.Fatal(err)
	}
	inv := invoicesOf(t, client, models.InvoiceKind)[0]

	client.Post(fmt.Sprintf("/factures/%d/envoi", inv.ID), nil).AssertFlash("toast", "Facture "+inv.Number+" envoyée par e-mail")
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": member.ID, "template_key": "invoice", "subject": "Ta facture " + inv.Number})
}

func TestTheAccountingExportListsInvoicesAndCreditNotes(t *testing.T) {
	client, _ := newBox(t)
	client.TravelTo(time.Date(2026, 12, 10, 10, 0, 0, 0, paris()))
	payment := models.Payment{Label: "Drop-in", AmountCents: 2400, Status: "paid", Method: "card"}
	if err := model.Create(client.Context(), &payment); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RefundPayment(client.Context(), payment, 1200, ""); err != nil {
		t.Fatal(err)
	}

	client.Get("/factures/export?du=2026-12-01&au=2026-12-31").AssertOK().AssertDownload("factures-2026-12-01-2026-12-31.csv").AssertSeeInOrder(
		"Facture;F-2026-00001;10/12/2026;;Client de passage;;"+fmt.Sprint(payment.ID)+";Carte bancaire;20 %;20,00;4,00;24,00",
		"Avoir;A-2026-00001;10/12/2026;F-2026-00001;Client de passage;;"+fmt.Sprint(payment.ID)+";Carte bancaire;20 %;-10,00;-2,00;-12,00;Remboursement",
	)
	client.Get("/factures/export?du=2027-01-01").AssertOK().AssertDontSee("F-2026-00001")
}

func TestTheDemoBoxInvoicesItsPaidPayments(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(tests.WithoutBox(client), &models.BoxSettings{Name: "CrossFit Test"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("demo")
	unpaid, err := db.Select[int64](client.Context(), `select count(*) from payments p where status = 'paid'
		and not exists (select 1 from invoices i where i.payment_id = p.id)`)
	if err != nil {
		t.Fatal(err)
	}
	if unpaid[0] != 0 {
		t.Errorf("%d paid demo payments have no invoice", unpaid[0])
	}
}
