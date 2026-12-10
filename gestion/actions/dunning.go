package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

// RunDunning follows up the refused payments: each one gets the email of the last step it has
// reached, once. A payment found late by several steps gets only the latest of them...
func RunDunning(ctx context.Context) (int, error) {
	if on, err := features.On(ctx, features.Dunning); err != nil || !on {
		return 0, err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	steps := box.DunningSteps.V
	if len(steps) == 0 {
		return 0, nil
	}
	loc := box.Location()
	today := date.TodayIn(ctx, loc)
	failed, err := model.Query[models.Payment]().With("user").WhereEq("status", "failed").WhereNotNull("user_id").
		WhereNotNull("failed_at").WhereLt("dunning_stage", len(steps)).OrderBy("failed_at").Get(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, p := range failed {
		days := DaysSince(*p.FailedAt, today, loc)
		stage := 0
		for i, s := range steps {
			if int64(days) >= s.Days {
				stage = i + 1
			}
		}
		if int64(stage) <= p.DunningStage || p.User == nil {
			continue
		}
		// Taking the stage first, the step is sent once even if two runs overlap...
		taken, err := model.Query[models.Payment]().WhereEq("id", p.ID).WhereEq("status", "failed").WhereLt("dunning_stage", stage).
			Update(ctx, db.Values{"dunning_stage": stage})
		if err != nil {
			return sent, err
		}
		if taken == 0 {
			continue
		}
		vars := map[string]string{"montant": Euros(p.AmountCents), "libelle": p.Label, "date": dayMonth(p.FailedAt.In(loc)),
			"jours": strconv.Itoa(days), "suspension": suspensionNotice(box, *p.FailedAt, days)}
		if err := Notify(ctx, steps[stage-1].Template, *p.User, vars); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

// DaysSince counts the calendar days in the box's time zone from at to today.
func DaysSince(at time.Time, today date.Date, loc *time.Location) int {
	from := date.Of(at.In(loc))
	return int(today.In(time.UTC).Sub(from.In(time.UTC)).Hours() / 24)
}

func suspensionNotice(box models.BoxSettings, failedAt time.Time, days int) string {
	if box.DunningSuspendDays <= 0 {
		return ""
	}
	if int64(days) >= box.DunningSuspendDays {
		return "Tes nouvelles réservations sont suspendues jusqu'au règlement."
	}
	until := failedAt.In(box.Location()).AddDate(0, 0, int(box.DunningSuspendDays))
	return "Sans règlement d'ici le " + dayMonth(until) + ", tes nouvelles réservations seront suspendues."
}

func dayMonth(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Day(), frenchMonths[t.Month()])
}

// BookingSuspension is the refused payment that keeps a member from booking, when the box
// suspends bookings after a payment stays refused for some days. Paying it lifts the suspension...
func BookingSuspension(ctx context.Context, memberID int64) (*models.Payment, error) {
	if on, err := features.On(ctx, features.Dunning); err != nil || !on {
		return nil, err
	}
	box, err := models.Box(ctx)
	if err != nil || box.DunningSuspendDays <= 0 {
		return nil, err
	}
	loc := box.Location()
	since := date.TodayIn(ctx, loc).AddDays(1 - int(box.DunningSuspendDays)).In(loc)
	p, err := model.Query[models.Payment]().WhereEq("user_id", memberID).WhereEq("status", "failed").
		WhereLt("failed_at", since).OrderBy("failed_at").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// SuspensionMessage explains a suspension to the member, or to the team booking for them.
func SuspensionMessage(ctx context.Context, p models.Payment, member models.User, self bool) string {
	when := dayMonth(p.FailedAt.In(timeZone(ctx)))
	if box, err := models.Box(ctx); err == nil {
		when = dayMonth(p.FailedAt.In(box.Location()))
	}
	if self {
		return fmt.Sprintf("Tes réservations sont suspendues : le paiement de %s (%s) est refusé depuis le %s. Règle-le à l'accueil ou mets à jour ton moyen de paiement pour réserver de nouveau.",
			Euros(p.AmountCents), p.Label, when)
	}
	return fmt.Sprintf("Réservations suspendues pour %s : paiement de %s refusé depuis le %s. Inscris-la de force si besoin.",
		member.Name(), Euros(p.AmountCents), when)
}

// checkSuspension refuses a booking while the member has a payment refused for too long...
func checkSuspension(ctx context.Context, member models.User, self bool) error {
	p, err := BookingSuspension(ctx, member.ID)
	if err != nil || p == nil {
		return err
	}
	return Refusal{Message: SuspensionMessage(ctx, *p, member, self)}
}
