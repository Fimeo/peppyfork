package paymentexports

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/payments"
)

var statuses = map[string]string{"paid": "Payé", "pending": "À encaisser", "failed": "Échoué", "refunded": "Remboursé", "cancelled": "Annulé"}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[payments.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := filters.Query(r).With("user").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	name := "paiements"
	if filters.Month != "" {
		name += "-" + filters.Month
	}
	return web.StreamDownload(name+".csv", func(w io.Writer) error {
		_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
		out := csv.NewWriter(w)
		out.Comma = ';'
		_ = out.Write([]string{"N°", "Date", "Échéance", "Adhérent", "E-mail", "Libellé", "Montant (€)", "Moyen", "Statut", "Motif d'échec"})
		for _, p := range rows {
			paid, due, who, email := "", "", "", ""
			if p.PaidAt != nil {
				paid = p.PaidAt.Format("02/01/2006")
			}
			if p.DueDate != nil {
				due = p.DueDate.Format("02/01/2006")
			}
			if p.User != nil {
				who, email = p.User.Name(), p.User.Email
			}
			amount := fmt.Sprintf("%d,%02d", p.AmountCents/100, p.AmountCents%100)
			if err := out.Write([]string{strconv.FormatInt(p.ID, 10), paid, due, who, email, p.Label, amount, p.Method, statuses[p.Status], p.FailureReason}); err != nil {
				return err
			}
		}
		out.Flush()
		return out.Error()
	})
}
