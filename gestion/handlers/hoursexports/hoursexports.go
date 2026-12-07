package hoursexports

import (
	"encoding/csv"
	"fmt"
	"io"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/hours"
)

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[hours.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	from, to, coachID := filters.Period(r)
	report, err := actions.HoursReport(r, from, to, coachID)
	if err != nil {
		return web.Fail(err)
	}
	return web.StreamDownload("heures-coachs-"+from.Format("2006-01")+".csv", func(w io.Writer) error {
		_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
		out := csv.NewWriter(w)
		out.Comma = ';'
		_ = out.Write([]string{"Coach", "Cours", "Heures de cours", "Autres heures", "Total heures", "Taux horaire (€)", "Montant (€)", "Participants"})
		for _, h := range report {
			_ = out.Write([]string{h.Coach.Name(), fmt.Sprint(h.Classes), decimalHours(h.ClassMinutes), decimalHours(h.OtherMinutes),
				decimalHours(h.TotalMinutes), cents(h.Coach.HourlyRateCents), cents(h.AmountCents), fmt.Sprint(h.Attendees)})
		}
		out.Flush()
		return out.Error()
	})
}

func decimalHours(minutes int64) string {
	return fmt.Sprintf("%d,%02d", minutes/60, minutes%60*100/60)
}

func cents(c int64) string {
	return fmt.Sprintf("%d,%02d", c/100, c%100)
}
