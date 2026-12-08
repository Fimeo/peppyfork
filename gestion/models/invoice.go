package models

import (
	"context"
	"errors"
	"sort"
	"time"

	"go.laravel.com/db"
)

const (
	InvoiceKind    = "invoice"
	CreditNoteKind = "credit_note"
)

// VatExemptMention is what a box under the VAT franchise must print on its invoices.
const VatExemptMention = "TVA non applicable, art. 293 B du CGI"

var ErrInvoiceFrozen = errors.New("an issued invoice cannot be changed or deleted")

// Invoice is an invoice or a credit note, as issued: who sold, to whom, what, for how much. It
// keeps a copy of the box's legal details and of the customer's, so it reads the same forever.
type Invoice struct {
	ID                int64                  `json:"id"`
	BoxID             int64                  `json:"box_id"`
	Kind              string                 `json:"kind"`
	Number            string                 `json:"number"`
	Year              int64                  `json:"year"`
	Sequence          int64                  `json:"sequence"`
	PaymentID         *int64                 `json:"payment_id"`
	CreditedInvoiceID *int64                 `json:"credited_invoice_id"`
	UserID            *int64                 `json:"user_id"`
	IssuedAt          time.Time              `json:"issued_at"`
	CustomerName      string                 `json:"customer_name" db:",default"`
	CustomerEmail     string                 `json:"customer_email" db:",default"`
	CustomerAddress   string                 `json:"customer_address" db:",default"`
	Seller            db.JSON[InvoiceSeller] `json:"seller"`
	Lines             db.JSON[[]InvoiceLine] `json:"lines"`
	TotalExclCents    int64                  `json:"total_excl_cents"`
	TotalVatCents     int64                  `json:"total_vat_cents"`
	TotalInclCents    int64                  `json:"total_incl_cents"`
	PaymentMethod     string                 `json:"payment_method" db:",default"`
	Reason            string                 `json:"reason" db:",default"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`

	Payment         *Payment `json:"payment,omitzero" model:"belongs_to"`
	CreditedInvoice *Invoice `json:"credited_invoice,omitzero" model:"belongs_to,foreign_key=credited_invoice_id"`
}

// InvoiceSeller is the box as its invoices name it.
type InvoiceSeller struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name"`
	LegalForm string `json:"legal_form"`
	Address   string `json:"address"`
	Zip       string `json:"zip"`
	City      string `json:"city"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Siret     string `json:"siret"`
	VatNumber string `json:"vat_number"`
	VatExempt bool   `json:"vat_exempt"`
	Footer    string `json:"footer"`
}

// InvoiceLine is one thing sold. Prices are the ones members pay, VAT included; the rate is in
// hundredths of a percent (2000 for 20 %).
type InvoiceLine struct {
	Label          string `json:"label"`
	Quantity       int64  `json:"quantity"`
	UnitInclCents  int64  `json:"unit_incl_cents"`
	VatRate        int64  `json:"vat_rate"`
	TotalExclCents int64  `json:"total_excl_cents"`
	TotalVatCents  int64  `json:"total_vat_cents"`
	TotalInclCents int64  `json:"total_incl_cents"`
}

// NewInvoiceLine splits what a line costs into its amount before VAT and its VAT.
func NewInvoiceLine(label string, quantity, unitIncl, rate int64) InvoiceLine {
	total := quantity * unitIncl
	excl := ExclOf(total, rate)
	return InvoiceLine{Label: label, Quantity: quantity, UnitInclCents: unitIncl, VatRate: rate,
		TotalExclCents: excl, TotalVatCents: total - excl, TotalInclCents: total}
}

// ExclOf is the amount before VAT of an amount VAT included, rounded to the nearest cent.
func ExclOf(incl, rate int64) int64 {
	if rate <= 0 {
		return incl
	}
	sign := int64(1)
	if incl < 0 {
		sign, incl = -1, -incl
	}
	base := 10000 + rate
	return sign * ((incl*10000*2 + base) / (2 * base))
}

func (Invoice) TableName() string { return "invoices" }

func (i Invoice) IsCreditNote() bool { return i.Kind == CreditNoteKind }

func (i Invoice) Title() string {
	if i.IsCreditNote() {
		return "Avoir"
	}
	return "Facture"
}

func (i Invoice) FileName() string { return i.Title() + " " + i.Number + ".pdf" }

// VatTotal is what an invoice adds up to at one VAT rate.
type VatTotal struct {
	Rate      int64 `json:"rate"`
	ExclCents int64 `json:"excl_cents"`
	VatCents  int64 `json:"vat_cents"`
	InclCents int64 `json:"incl_cents"`
}

// VatTotals groups the lines by VAT rate, highest rate first.
func (i Invoice) VatTotals() []VatTotal {
	byRate := map[int64]*VatTotal{}
	for _, l := range i.Lines.V {
		t, ok := byRate[l.VatRate]
		if !ok {
			t = &VatTotal{Rate: l.VatRate}
			byRate[l.VatRate] = t
		}
		t.ExclCents += l.TotalExclCents
		t.VatCents += l.TotalVatCents
		t.InclCents += l.TotalInclCents
	}
	out := make([]VatTotal, 0, len(byRate))
	for _, t := range byRate {
		out = append(out, *t)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Rate > out[b].Rate })
	return out
}

func (i *Invoice) Updating(context.Context, db.Values) error { return ErrInvoiceFrozen }

func (i *Invoice) Deleting(context.Context) error { return ErrInvoiceFrozen }

// DunningStep is one follow-up of a refused payment: the email sent so many days after the refusal.
type DunningStep struct {
	Days     int64  `json:"days"`
	Template string `json:"template"`
}
