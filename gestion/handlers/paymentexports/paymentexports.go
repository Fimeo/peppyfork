// Package paymentexports writes the payments as a CSV file for the accountant: one row per thing
// sold (each article of a shop sale, the formula of a membership), with when it was due and paid,
// how, and the payment provider's reference to match the bank statements.
package paymentexports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/payments"
	"app/models"
)

var (
	statuses = map[string]string{"paid": "Payé", "pending": "À encaisser", "failed": "Échoué", "refunded": "Remboursé", "cancelled": "Annulé"}
	methods  = map[string]string{"sepa": "Prélèvement SEPA", "online": "Paiement en ligne", "card": "CB sur place", "cash": "Espèces",
		"transfer": "Virement", "check": "Chèque", "free": "Offert"}
	header = []string{"N° paiement", "N° vente", "Date d'encaissement", "Échéance", "Client", "E-mail", "Nature", "Article ou formule",
		"Quantité", "Prix unitaire (€)", "Montant (€)", "Moyen", "Prestataire", "Référence prestataire", "Statut", "Motif d'échec"}
)

// line is a row of the export: what was sold, for how much.
type line struct {
	nature, item       string
	quantity, unit, in int64
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[payments.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := filters.Query(r).With("user", "subscription.offer", "sale.items").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	loc := box.Location()
	name := "paiements"
	if filters.Month != "" {
		name += "-" + filters.Month
	}
	return web.StreamDownload(name+".csv", func(w io.Writer) error {
		_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
		out := csv.NewWriter(w)
		out.Comma = ';'
		if err := out.Write(header); err != nil {
			return err
		}
		for _, p := range rows {
			for _, l := range lines(p) {
				if err := out.Write(row(p, l, loc)); err != nil {
					return err
				}
			}
		}
		out.Flush()
		return out.Error()
	})
}

func row(p models.Payment, l line, loc *time.Location) []string {
	paid, due, sale, who, email := "", "", "", "", ""
	if p.PaidAt != nil {
		paid = p.PaidAt.In(loc).Format("02/01/2006")
	}
	if p.DueDate != nil {
		due = p.DueDate.Format("02/01/2006")
	}
	if p.User != nil {
		who, email = p.User.Name(), p.User.Email
	}
	if p.Sale != nil {
		sale = strconv.FormatInt(p.Sale.ID, 10)
		if who == "" {
			who = p.Sale.CustomerName
		}
	}
	status := statuses[p.Status]
	if p.Status == "pending" && p.ProviderRef != "" {
		status = "Prélèvement en cours"
	}
	return []string{strconv.FormatInt(p.ID, 10), sale, paid, due, who, email, l.nature, l.item,
		strconv.FormatInt(l.quantity, 10), euros(l.unit), euros(l.in), methods[p.Method], p.Provider, p.ProviderRef,
		status, p.FailureReason}
}

// lines splits a payment into what it paid for. A shop sale gives one line per article; what the
// articles do not explain (a rounding, a sale paid in part) stays on a last line, so the lines
// always add up to the payment.
func lines(p models.Payment) []line {
	switch {
	case p.Sale != nil && len(p.Sale.Items) > 0:
		var out []line
		left := p.AmountCents
		for _, item := range p.Sale.Items {
			amount := item.Quantity * item.UnitPriceCents
			out = append(out, line{"Boutique", item.Name, item.Quantity, item.UnitPriceCents, amount})
			left -= amount
		}
		if left != 0 {
			out = append(out, line{"Boutique", "Écart avec le paiement", 1, left, left})
		}
		return out
	case p.Subscription != nil && p.Subscription.Offer != nil:
		nature := "Formule"
		if p.Subscription.Offer.IsRecurring() {
			nature = "Abonnement"
		}
		return []line{{nature, p.Label, 1, p.AmountCents, p.AmountCents}}
	case p.BookingID != nil:
		return []line{{"Séance", p.Label, 1, p.AmountCents, p.AmountCents}}
	}
	return []line{{"Autre", p.Label, 1, p.AmountCents, p.AmountCents}}
}

func euros(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d,%02d", sign, cents/100, cents%100)
}
