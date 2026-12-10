package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

// InvoicePayment issues the invoice of a payment that is paid, unless it already has one that no
// credit note cancelled. It runs whenever a payment becomes paid, whatever made it paid...
func InvoicePayment(ctx context.Context, paymentID int64) error {
	return invoicePaymentAt(ctx, paymentID, time.Time{})
}

func invoicePaymentAt(ctx context.Context, paymentID int64, issuedAt time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		p, err := model.Query[models.Payment]().With("user", "subscription.offer", "sale.items").LockForUpdate().Find(ctx, paymentID)
		if err != nil {
			return err
		}
		if p.Status != "paid" || p.AmountCents <= 0 {
			return nil
		}
		open, err := openInvoices(ctx, p.ID)
		if err != nil || len(open) > 0 {
			return err
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		live := issuedAt.IsZero()
		if live {
			issuedAt = date.Now(ctx)
		}
		inv := models.Invoice{
			BoxID: box.ID, Kind: models.InvoiceKind, PaymentID: &p.ID, UserID: p.UserID, IssuedAt: issuedAt,
			Seller: db.NewJSON(sellerOf(box)), Lines: db.NewJSON(invoiceLines(p, box)), PaymentMethod: p.Method,
		}
		inv.CustomerName, inv.CustomerEmail, inv.CustomerAddress = customerOf(p)
		if err := issue(ctx, box, &inv); err != nil {
			return err
		}
		if live && box.InvoiceEmail {
			return EmailInvoice(ctx, inv, false)
		}
		return nil
	})
}

// CreditPayment cancels what is left of the payment's invoices with credit notes, when a paid
// payment is refunded, cancelled or put back as owed...
func CreditPayment(ctx context.Context, paymentID int64, reason string) error {
	open, err := openInvoices(ctx, paymentID)
	if err != nil {
		return err
	}
	for _, inv := range open {
		if _, err := IssueCreditNote(ctx, inv, 0, reason); err != nil {
			return err
		}
	}
	return nil
}

// IssueCreditNote credits amount of an invoice, or all that is left of it for 0, spreading a
// partial credit over the invoice's VAT rates in proportion...
func IssueCreditNote(ctx context.Context, inv models.Invoice, amount int64, reason string) (models.Invoice, error) {
	var note models.Invoice
	err := db.Transaction(ctx, func(ctx context.Context) error {
		inv, err := model.Query[models.Invoice]().LockForUpdate().Find(ctx, inv.ID)
		if err != nil {
			return err
		}
		if inv.IsCreditNote() {
			return refuse("Un avoir ne se rembourse pas : rembourse sa facture")
		}
		credited, err := CreditedCents(ctx, inv.ID)
		if err != nil {
			return err
		}
		left := inv.TotalInclCents - credited
		if amount == 0 {
			amount = left
		}
		if left <= 0 {
			return refuse("La facture %s est déjà entièrement remboursée", inv.Number)
		}
		if amount < 0 || amount > left {
			return refuse("Il reste %s à rembourser sur la facture %s", Euros(left), inv.Number)
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		lines := inv.Lines.V
		if credited > 0 || amount != inv.TotalInclCents {
			lines = partialLines(inv, amount)
		}
		note = models.Invoice{
			BoxID: box.ID, Kind: models.CreditNoteKind, PaymentID: inv.PaymentID, CreditedInvoiceID: &inv.ID, UserID: inv.UserID,
			IssuedAt: date.Now(ctx), CustomerName: inv.CustomerName, CustomerEmail: inv.CustomerEmail,
			CustomerAddress: inv.CustomerAddress, Seller: db.NewJSON(sellerOf(box)), Lines: db.NewJSON(lines),
			PaymentMethod: inv.PaymentMethod, Reason: reason,
		}
		if err := issue(ctx, box, &note); err != nil {
			return err
		}
		note.CreditedInvoice = &inv
		return nil
	})
	return note, err
}

// CreditedCents is how much of an invoice its credit notes gave back.
func CreditedCents(ctx context.Context, invoiceID int64) (int64, error) {
	return model.Query[models.Invoice]().WhereEq("credited_invoice_id", invoiceID).Sum[int64](ctx, "total_incl_cents")
}

func openInvoices(ctx context.Context, paymentID int64) ([]models.Invoice, error) {
	invoices, err := model.Query[models.Invoice]().WhereEq("payment_id", paymentID).WhereEq("kind", models.InvoiceKind).
		WhereRaw("total_incl_cents > (select coalesce(sum(c.total_incl_cents), 0) from invoices c where c.credited_invoice_id = invoices.id)").
		OrderBy("id").Get(ctx)
	return invoices, err
}

// issue numbers the document and stores it. The number comes from a counter row locked until the
// transaction ends, so a rolled back invoice gives its number back and no number is ever skipped...
func issue(ctx context.Context, box models.BoxSettings, inv *models.Invoice) error {
	for _, l := range inv.Lines.V {
		inv.TotalExclCents += l.TotalExclCents
		inv.TotalVatCents += l.TotalVatCents
		inv.TotalInclCents += l.TotalInclCents
	}
	inv.Year = int64(inv.IssuedAt.In(box.Location()).Year())
	seq, err := db.Select[int64](ctx, `insert into invoice_sequences (box_id, kind, year, last_number, created_at, updated_at)
		values (?, ?, ?, 1, now(), now())
		on conflict (box_id, kind, year) do update set last_number = invoice_sequences.last_number + 1, updated_at = now()
		returning last_number`, inv.BoxID, inv.Kind, inv.Year)
	if err != nil {
		return err
	}
	inv.Sequence = seq[0]
	inv.Number = InvoiceNumber(inv.Kind, inv.Year, inv.Sequence)
	return model.Create(ctx, inv)
}

// InvoiceNumber reads F-2026-00042 for an invoice and A-2026-00003 for a credit note.
func InvoiceNumber(kind string, year, sequence int64) string {
	prefix := "F"
	if kind == models.CreditNoteKind {
		prefix = "A"
	}
	return fmt.Sprintf("%s-%d-%05d", prefix, year, sequence)
}

func sellerOf(box models.BoxSettings) models.InvoiceSeller {
	legal := box.LegalName
	if legal == "" {
		legal = box.Name
	}
	return models.InvoiceSeller{Name: box.Name, LegalName: legal, LegalForm: box.LegalForm, Address: box.Address, Zip: box.Zip,
		City: box.City, Email: box.Email, Phone: box.Phone, Siret: box.Siret, VatNumber: box.VatNumber, VatExempt: box.VatExempt,
		Footer: box.InvoiceFooter}
}

func customerOf(p models.Payment) (name, email, address string) {
	if p.User != nil {
		u := p.User
		address = strings.TrimSpace(strings.Join(nonEmpty(u.Address, strings.TrimSpace(u.Zip+" "+u.City)), ", "))
		return u.Name(), u.Email, address
	}
	if p.Sale != nil && p.Sale.CustomerName != "" {
		return p.Sale.CustomerName, "", ""
	}
	return "Client de passage", "", ""
}

func nonEmpty(parts ...string) []string {
	out := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

// invoiceLines details what a payment paid for, at the VAT rate of each thing: goods for the shop,
// services for the rest. What the details do not explain, such as a discount, is a last line, so
// the invoice always adds up to what was paid...
func invoiceLines(p models.Payment, box models.BoxSettings) []models.InvoiceLine {
	goods, services := box.VatRateGoods, box.VatRateServices
	if box.VatExempt {
		goods, services = 0, 0
	}
	var lines []models.InvoiceLine
	switch {
	case p.Sale != nil && len(p.Sale.Items) > 0:
		left := p.AmountCents
		for _, item := range p.Sale.Items {
			lines = append(lines, models.NewInvoiceLine(item.Name, item.Quantity, item.UnitPriceCents, goods))
			left -= item.Quantity * item.UnitPriceCents
		}
		if left < 0 {
			lines = append(lines, models.NewInvoiceLine("Remise", 1, left, goods))
		} else if left > 0 {
			lines = append(lines, models.NewInvoiceLine("Complément", 1, left, goods))
		}
	case p.Subscription != nil && p.Subscription.RegistrationFee > 0 && strings.HasSuffix(p.Label, feeSuffix) &&
		p.AmountCents > p.Subscription.RegistrationFee:
		fee := p.Subscription.RegistrationFee
		lines = append(lines,
			models.NewInvoiceLine(strings.TrimSuffix(p.Label, feeSuffix), 1, p.AmountCents-fee, services),
			models.NewInvoiceLine("Frais d'inscription", 1, fee, services))
	default:
		label := p.Label
		if label == "" {
			label = "Paiement n°" + fmt.Sprint(p.ID)
		}
		lines = append(lines, models.NewInvoiceLine(label, 1, p.AmountCents, services))
	}
	return lines
}

const feeSuffix = " + frais d'inscription"

func partialLines(inv models.Invoice, amount int64) []models.InvoiceLine {
	groups := inv.VatTotals()
	lines := make([]models.InvoiceLine, 0, len(groups))
	left := amount
	for i, g := range groups {
		share := left
		if i < len(groups)-1 {
			share = (g.InclCents*amount*2 + inv.TotalInclCents) / (2 * inv.TotalInclCents)
		}
		left -= share
		label := "Remboursement · facture " + inv.Number
		if len(groups) > 1 {
			label += fmt.Sprintf(" (TVA %s)", VatRateLabel(g.Rate))
		}
		lines = append(lines, models.NewInvoiceLine(label, 1, share, g.Rate))
	}
	return lines
}

// VatRateLabel reads 2000 as « 20 % » and 550 as « 5,5 % ».
func VatRateLabel(rate int64) string {
	s := fmt.Sprintf("%d", rate/100)
	if rest := rate % 100; rest != 0 {
		s += strings.TrimRight(fmt.Sprintf(",%02d", rest), "0")
	}
	return s + " %"
}

// creditReasons says why a paid payment's invoice is credited, after what the payment became.
var creditReasons = map[string]string{
	"refunded":  "Remboursement",
	"cancelled": "Annulation",
	"pending":   "Paiement remis en attente",
	"failed":    "Paiement refusé",
}

// SettleInvoicing keeps the invoices in step with a payment whose status changed: an invoice when
// it becomes paid, a credit note when it stops being paid...
func SettleInvoicing(ctx context.Context, p models.Payment, oldStatus string) error {
	if p.Status == "paid" {
		// Without invoicing a paid payment gets no invoice, while one already issued is still
		// credited below if the payment stops being paid...
		if on, err := features.On(ctx, features.Invoices); err != nil || !on {
			return err
		}
		return InvoicePayment(ctx, p.ID)
	}
	if oldStatus == "paid" {
		return CreditPayment(ctx, p.ID, creditReasons[p.Status])
	}
	return nil
}

// BackfillInvoices invoices the paid payments that have none, in the order they were paid and
// dated on that day, for data that existed before invoicing (the demo box)...
func BackfillInvoices(ctx context.Context) (int, error) {
	ids, err := db.Select[int64](ctx, `select id from payments p where status = 'paid' and amount_cents > 0
		and not exists (select 1 from invoices i where i.payment_id = p.id) order by coalesce(paid_at, created_at), id`)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		p, err := model.Find[models.Payment](ctx, id)
		if err != nil {
			return 0, err
		}
		at := p.CreatedAt
		if p.PaidAt != nil {
			at = *p.PaidAt
		}
		if err := invoicePaymentAt(ctx, id, at); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

// IssueMissingInvoices invoices the payments paid in the last days that still have no invoice,
// such as one marked paid by a bulk update that no event follows...
func IssueMissingInvoices(ctx context.Context) (int, error) {
	if on, err := features.On(ctx, features.Invoices); err != nil || !on {
		return 0, err
	}
	ids, err := db.Select[int64](ctx, `select id from payments p where status = 'paid' and amount_cents > 0 and paid_at >= ?
		and not exists (select 1 from invoices i where i.payment_id = p.id and i.kind = 'invoice') order by paid_at, id`,
		date.Now(ctx).AddDate(0, 0, -7))
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if err := InvoicePayment(ctx, id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

// EmailInvoice sends the invoice as a PDF to its customer. Sent by hand, a missing address or a
// turned off template is said; sent on its own, it is skipped quietly...
func EmailInvoice(ctx context.Context, inv models.Invoice, byHand bool) error {
	if inv.CustomerEmail == "" {
		if byHand {
			return refuse("Ce client n'a pas d'adresse e-mail")
		}
		return nil
	}
	tpl, err := templateFor(ctx, "invoice")
	if err != nil {
		return err
	}
	if !tpl.Enabled {
		if byHand {
			return templateOff("invoice")
		}
		return nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	firstName := inv.CustomerName
	if inv.UserID != nil {
		u, err := model.Find[models.User](ctx, *inv.UserID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			firstName = u.FirstName
		}
	}
	vars := map[string]string{"document": strings.ToLower(inv.Title()), "numero": inv.Number, "montant": Euros(inv.TotalInclCents)}
	return queueEmailWith(ctx, box, tpl, inv.UserID, inv.CustomerEmail, firstName, vars, inv.ID)
}

// RefundPayment gives back part or all of a paid payment with a credit note on its invoice. Once
// nothing is left of the invoice, the payment is refunded...
func RefundPayment(ctx context.Context, payment models.Payment, amount int64, reason string) (models.Invoice, error) {
	var note models.Invoice
	err := db.Transaction(ctx, func(ctx context.Context) error {
		p, err := model.Query[models.Payment]().LockForUpdate().Find(ctx, payment.ID)
		if err != nil {
			return err
		}
		if p.Status != "paid" {
			return refuse("Seul un paiement encaissé peut être remboursé")
		}
		open, err := openInvoices(ctx, p.ID)
		if err != nil {
			return err
		}
		if len(open) == 0 {
			return refuse("Ce paiement n'a pas de facture à rembourser")
		}
		if reason == "" {
			reason = "Remboursement"
		}
		if note, err = IssueCreditNote(ctx, open[0], amount, reason); err != nil {
			return err
		}
		left, err := openInvoices(ctx, p.ID)
		if err != nil || len(left) > 0 {
			return err
		}
		return model.Update(ctx, &p, db.Values{"status": "refunded"})
	})
	if err == nil {
		slog.InfoContext(ctx, "Payment refunded.", "payment_id", payment.ID, "amount_cents", amount, "credit_note_id", note.ID)
	}
	return note, err
}
