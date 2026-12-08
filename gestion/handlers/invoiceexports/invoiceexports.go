// Package invoiceexports writes the invoices and credit notes of a period as a CSV file for the
// accountant: one row per document and VAT rate, credit notes as negative amounts.
package invoiceexports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/invoices"
	"app/handlers/support"
	"app/models"
)

var header = []string{"Type", "Numéro", "Date", "Facture d'origine", "Client", "E-mail", "N° paiement", "Moyen de paiement",
	"Taux de TVA", "Montant HT (€)", "TVA (€)", "Montant TTC (€)", "Motif"}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[invoices.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := filters.Query(r).With("credited_invoice").OrderBy("issued_at").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := support.Location(r)
	name := "factures"
	if filters.From != "" || filters.To != "" {
		name += "-" + filters.From + "-" + filters.To
	}
	return web.StreamDownload(name+".csv", func(w io.Writer) error {
		_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
		out := csv.NewWriter(w)
		out.Comma = ';'
		if err := out.Write(header); err != nil {
			return err
		}
		for _, inv := range rows {
			sign, kind, origin, payment := int64(1), "Facture", "", ""
			if inv.IsCreditNote() {
				sign, kind = -1, "Avoir"
				if inv.CreditedInvoice != nil {
					origin = inv.CreditedInvoice.Number
				}
			}
			if inv.PaymentID != nil {
				payment = strconv.FormatInt(*inv.PaymentID, 10)
			}
			for _, t := range inv.VatTotals() {
				rate := actions.VatRateLabel(t.Rate)
				if inv.Seller.V.VatExempt {
					rate = models.VatExemptMention
				}
				if err := out.Write([]string{kind, inv.Number, inv.IssuedAt.In(loc).Format("02/01/2006"), origin, inv.CustomerName,
					inv.CustomerEmail, payment, actions.MethodLabels[inv.PaymentMethod], rate, euros(sign * t.ExclCents),
					euros(sign * t.VatCents), euros(sign * t.InclCents), inv.Reason}); err != nil {
					return err
				}
			}
		}
		out.Flush()
		return out.Error()
	})
}

func euros(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d,%02d", sign, cents/100, cents%100)
}
