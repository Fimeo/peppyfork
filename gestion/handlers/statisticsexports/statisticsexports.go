// Package statisticsexports writes one table of the statistics page as a CSV file, for the
// period the page shows.
package statisticsexports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/statistics"
	"app/handlers/support"
)

type table struct {
	name   string
	header []string
	rows   func(ctx context.Context, p actions.Period, today date.Date, now time.Time, loc *time.Location) ([][]string, error)
}

var tables = map[string]table{
	"revenus": {"revenus", []string{"Mois", "Formules (€)", "Frais d'inscription (€)", "Drop-in / essai (€)", "Boutique (€)", "Autres (€)", "Total (€)"},
		func(ctx context.Context, p actions.Period, _ date.Date, _ time.Time, _ *time.Location) ([][]string, error) {
			months, err := actions.Revenue(ctx, actions.ChartPeriod(p))
			out := [][]string{}
			for _, m := range months {
				out = append(out, []string{m.Month, euros(m.Formulas), euros(m.Fees), euros(m.Dropins), euros(m.Shop), euros(m.Other), euros(m.Total)})
			}
			return out, err
		}},
	"previsions": {"previsions", []string{"Mois", "Échéances des abonnements (€)", "Paiements à encaisser (€)", "Total prévu (€)"},
		func(ctx context.Context, _ actions.Period, today date.Date, _ time.Time, _ *time.Location) ([][]string, error) {
			months, err := actions.Forecast(ctx, today, 3)
			out := [][]string{}
			for _, m := range months {
				out = append(out, []string{m.Month, euros(m.Scheduled), euros(m.Pending), euros(m.Total)})
			}
			return out, err
		}},
	"mrr": {"mrr", []string{"Jour", "MRR (€)", "Abonnés mensuels", "Adhérents actifs"},
		func(ctx context.Context, p actions.Period, today date.Date, _ time.Time, _ *time.Location) ([][]string, error) {
			points, err := actions.MRR(ctx, actions.MonthEnds(actions.ChartPeriod(p), today))
			out := [][]string{}
			for _, m := range points {
				out = append(out, []string{m.Day.Format("02/01/2006"), euros(m.MRR), itoa(m.Payers), itoa(m.Members)})
			}
			return out, err
		}},
	"adherents": {"adherents", []string{"Mois", "Actifs en fin de mois", "Arrivées", "Départs"},
		func(ctx context.Context, p actions.Period, today date.Date, _ time.Time, _ *time.Location) ([][]string, error) {
			months, err := actions.MemberMonths(ctx, actions.ChartPeriod(p), today)
			out := [][]string{}
			for _, m := range months {
				out = append(out, []string{m.Month.Format("2006-01"), itoa(m.Active), itoa(m.New), itoa(m.Lost)})
			}
			return out, err
		}},
	"departs": {"departs-a-venir", []string{"Adhérent", "Formule", "Dernier jour", "Résiliée", "Impayé"},
		func(ctx context.Context, _ actions.Period, today date.Date, _ time.Time, _ *time.Location) ([][]string, error) {
			rows, err := actions.Departures(ctx, today, 30)
			out := [][]string{}
			for _, d := range rows {
				out = append(out, []string{d.FirstName + " " + d.LastName, d.Offer, d.LastDay.Format("02/01/2006"), yes(d.Resiliated), yes(d.PaymentLate)})
			}
			return out, err
		}},
	"types":    loadTable("remplissage-par-type", "Type de cours", func(s actions.ClassStats) []actions.Load { return s.ByType }),
	"creneaux": loadTable("remplissage-par-creneau", "Créneau", func(s actions.ClassStats) []actions.Load { return s.BySlot }),
	"jours":    loadTable("remplissage-par-jour", "Jour", func(s actions.ClassStats) []actions.Load { return s.ByWeekday }),
	"grille":   loadTable("remplissage-jour-heure", "Jour et heure", func(s actions.ClassStats) []actions.Load { return s.Heatmap }),
	"coachs":   loadTable("remplissage-par-coach", "Coach", func(s actions.ClassStats) []actions.Load { return s.ByCoach }),
	"frequentation": {"frequentation", []string{"Adhérent", "Formule", "Depuis le", "Séances", "Séances / semaine", "Dernière séance"},
		func(ctx context.Context, p actions.Period, today date.Date, now time.Time, loc *time.Location) ([][]string, error) {
			rows, err := actions.Attendance(ctx, p, today, now)
			out := [][]string{}
			for _, a := range rows {
				out = append(out, []string{a.FirstName + " " + a.LastName, a.Offer, a.Since.Format("02/01/2006"), itoa(a.Visits),
					decimal(a.PerWeek), when(a.LastVisit, loc)})
			}
			return out, err
		}},
	"inactifs": {"inactifs-14-jours", []string{"Adhérent", "Formule", "Dernière séance", "Jours sans venir"},
		func(ctx context.Context, _ actions.Period, today date.Date, now time.Time, loc *time.Location) ([][]string, error) {
			rows, err := actions.Inactive(ctx, today, now, 14)
			out := [][]string{}
			for _, m := range rows {
				days := "Jamais venu"
				if m.Days != nil {
					days = itoa(*m.Days)
				}
				out = append(out, []string{m.FirstName + " " + m.LastName, m.Offer, when(m.LastVisit, loc), days})
			}
			return out, err
		}},
}

func loadTable(name, label string, pick func(actions.ClassStats) []actions.Load) table {
	return table{name, []string{label, "Cours", "Places", "Réservations", "Remplissage (%)", "Présents", "Absents", "Annulations tardives", "Présence (%)"},
		func(ctx context.Context, p actions.Period, _ date.Date, now time.Time, _ *time.Location) ([][]string, error) {
			classes, err := actions.ClassLoads(ctx, p, now)
			if err != nil {
				return nil, err
			}
			stats, err := actions.ClassBreakdown(ctx, classes)
			out := [][]string{}
			for _, l := range pick(stats) {
				out = append(out, []string{l.Label, itoa(l.Classes), itoa(l.Capacity), itoa(l.Booked), decimal(l.FillPc),
					itoa(l.Present), itoa(l.Absent), itoa(l.LateCancels), decimal(l.AttendancePc)})
			}
			return out, err
		}}
}

func Show(r *web.Request) *web.Response {
	t, ok := tables[r.PathValue("table")]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	filters, err := r.Query[statistics.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	loc := support.Location(r)
	today := date.TodayIn(r, loc)
	_, p, _ := filters.Periods(today)
	rows, err := t.rows(r, p, today, date.Now(r), loc)
	if err != nil {
		return web.Fail(err)
	}
	name := fmt.Sprintf("statistiques-%s-%s-%s.csv", t.name, p.From, p.Last())
	return web.StreamDownload(name, func(w io.Writer) error {
		_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
		out := csv.NewWriter(w)
		out.Comma = ';'
		if err := out.Write(t.header); err != nil {
			return err
		}
		if err := out.WriteAll(rows); err != nil {
			return err
		}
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

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func decimal(f float64) string {
	return strings.Replace(strconv.FormatFloat(f, 'f', 1, 64), ".", ",", 1)
}

func yes(b bool) string {
	if b {
		return "Oui"
	}
	return "Non"
}

func when(t *time.Time, loc *time.Location) string {
	if t == nil {
		return ""
	}
	return t.In(loc).Format("02/01/2006 15:04")
}
