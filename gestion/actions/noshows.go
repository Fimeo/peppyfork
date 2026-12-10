package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

// missedLookback is how far back the check-in sweep looks for members who never showed up: a
// class long over, from before check-in was turned on, is left alone...
const missedLookback = 24 * time.Hour

// MarkAttendance records whether a booked person came. Marking a member absent applies the box's
// no-show penalties; marking them present again undoes them, as a correction...
func MarkAttendance(ctx context.Context, booking models.Booking, attendance *string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		values := db.Values{"attendance": attendance}
		present := attendance != nil && *attendance == "present"
		switch {
		case present && booking.CheckedInAt == nil:
			values["checked_in_at"], values["checkin_method"] = date.Now(ctx), CheckinDesk
		case !present:
			values["checked_in_at"], values["checkin_method"] = nil, nil
		}
		if err := model.Update(ctx, &booking, values); err != nil {
			return err
		}
		if attendance != nil && *attendance == "absent" {
			return RecordNoShow(ctx, booking, models.NoShowByStaff)
		}
		if present {
			if err := TrialAttended(ctx, booking); err != nil {
				return err
			}
		}
		return ClearNoShow(ctx, booking.ID)
	})
}

// RecordNoShow applies the box's penalties to a member who booked and did not come: the session
// given back unless absences use it, a fee to collect, bookings suspended after too many absences
// in a while. A booking is penalized once, and drop-ins and trials never...
func RecordNoShow(ctx context.Context, booking models.Booking, source string) error {
	if booking.Kind != "member" || booking.UserID == nil || booking.Status != models.Booked {
		return nil
	}
	if on, err := features.On(ctx, features.NoShows); err != nil || !on {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		exists, err := model.Query[models.NoShow]().WhereEq("booking_id", booking.ID).Exists(ctx)
		if err != nil || exists {
			return err
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		class, err := model.Query[models.Class]().With("class_type").Find(ctx, booking.ClassID)
		if err != nil {
			return err
		}
		member, err := model.Find[models.User](ctx, *booking.UserID)
		if err != nil {
			return err
		}
		vars := classVars(ctx, class, box)
		noShow := models.NoShow{BookingID: booking.ID, UserID: member.ID, ClassID: class.ID, OccurredAt: class.StartsAt,
			Source: source, SessionUsed: box.NoShowUsesSession, User: &member}

		if !noShow.SessionUsed {
			if err := giveSessionBack(ctx, booking); err != nil {
				return err
			}
		}
		if box.NoShowFeeCents > 0 {
			fee := models.Payment{UserID: &member.ID, BookingID: &booking.ID, AmountCents: box.NoShowFeeCents, Status: "pending",
				Label: fmt.Sprintf("Absence non excusée · %s %s %s", vars["cours"], vars["date"], vars["heure"])}
			if err := model.Create(ctx, &fee); err != nil {
				return err
			}
			noShow.PaymentID = &fee.ID
		}
		if err := model.Create(ctx, &noShow); err != nil {
			return err
		}
		if box.NoShowBanAfter > 0 {
			n, err := countedNoShows(ctx, member.ID, noShow.OccurredAt, box)
			if err != nil {
				return err
			}
			if n >= box.NoShowBanAfter {
				until := date.Now(ctx).AddDate(0, 0, int(box.NoShowBanDays))
				if err := model.Update(ctx, &noShow, db.Values{"banned_until": until}); err != nil {
					return err
				}
				noShow.BannedUntil = &until
			}
		}

		vars["consequences"] = consequences(noShow, box)
		return Notify(ctx, "no_show", member, vars)
	})
}

// consequences tells the member, in their email, what this absence costs them...
func consequences(n models.NoShow, box models.BoxSettings) string {
	var lines []string
	if n.SessionUsed {
		lines = append(lines, "La séance est décomptée de ta formule.")
	}
	if n.PaymentID != nil {
		lines = append(lines, fmt.Sprintf("Des frais d'absence de %s sont à régler à l'accueil.", Euros(box.NoShowFeeCents)))
	}
	if n.BannedUntil != nil {
		at := n.BannedUntil.In(box.Location())
		lines = append(lines, fmt.Sprintf("C'est ta %de absence sans prévenir en %d jours : tes réservations sont suspendues jusqu'au %s à %s.",
			box.NoShowBanAfter, box.NoShowBanWindowDays, FrenchDate(at), at.Format("15h04")))
	}
	return strings.Join(lines, " ")
}

// WaiveNoShow lifts what an absence cost: the session comes back, an unpaid fee is cancelled and
// a suspension it started ends. A fee already paid stays, to be refunded by hand...
func WaiveNoShow(ctx context.Context, noShow models.NoShow, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		noShow, err := model.Query[models.NoShow]().With("user").LockForUpdate().Find(ctx, noShow.ID)
		if err != nil {
			return err
		}
		if noShow.Waived() {
			return refuse("Cette absence est déjà levée")
		}
		booking, err := model.Find[models.Booking](ctx, noShow.BookingID)
		if err != nil {
			return err
		}
		if noShow.SessionUsed {
			if err := giveSessionBack(ctx, booking); err != nil {
				return err
			}
		}
		if err := cancelFee(ctx, noShow); err != nil {
			return err
		}
		values := db.Values{"waived_at": date.Now(ctx), "waive_reason": reason, "session_used": false, "banned_until": nil}
		if user := models.CurrentUser(ctx); user != nil {
			values["waived_by_id"] = user.ID
		}
		if err := model.Update(ctx, &noShow, values); err != nil {
			return err
		}
		return reviewBans(ctx, noShow.UserID)
	})
}

// ClearNoShow forgets the absence of a booking the team marks present after all: the member came,
// so the session is used, and nothing else is owed...
func ClearNoShow(ctx context.Context, bookingID int64) error {
	noShow, err := model.Query[models.NoShow]().With("user").WhereEq("booking_id", bookingID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if !noShow.SessionUsed {
		booking, err := model.Find[models.Booking](ctx, bookingID)
		if err != nil {
			return err
		}
		if booking.SubscriptionID != nil {
			if _, err := model.Query[models.Subscription]().WhereEq("id", *booking.SubscriptionID).WhereGt("sessions_left", 0).
				Decrement(ctx, "sessions_left", 1); err != nil {
				return err
			}
		}
	}
	if err := cancelFee(ctx, noShow); err != nil {
		return err
	}
	if err := model.Delete(ctx, &noShow); err != nil {
		return err
	}
	return reviewBans(ctx, noShow.UserID)
}

// MarkMissedClasses marks absent, with the box's penalties, the members who booked a class that
// ended without them checking in, when the box asks members to check in every time...
func MarkMissedClasses(ctx context.Context) (int, error) {
	if on, err := allOn(ctx, features.Checkin, features.NoShows); err != nil || !on {
		return 0, err
	}
	box, err := models.Box(ctx)
	if err != nil || !box.CheckinEnabled || !box.CheckinRequired {
		return 0, err
	}
	now := date.Now(ctx)
	missed, err := model.Query[models.Booking]().
		WhereEq("status", models.Booked).WhereEq("kind", "member").WhereNotNull("user_id").
		WhereNull("attendance").WhereNull("checked_in_at").
		WhereRaw("class_id in (select id from classes where cancelled_at is null and ends_at <= ? and ends_at > ?)", now, now.Add(-missedLookback)).
		OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	for _, booking := range missed {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			n, err := model.Query[models.Booking]().WhereEq("id", booking.ID).WhereNull("attendance").WhereNull("checked_in_at").
				Update(ctx, db.Values{"attendance": "absent"})
			if err != nil || n == 0 {
				return err
			}
			return RecordNoShow(ctx, booking, models.NoShowByCheckin)
		})
		if err != nil {
			return 0, err
		}
	}
	return len(missed), nil
}

// BannedUntil is when the member may book again, or nil when they may now...
func BannedUntil(ctx context.Context, userID int64) (*time.Time, error) {
	until, err := model.Query[models.NoShow]().WhereEq("user_id", userID).WhereNull("waived_at").
		WhereGt("banned_until", date.Now(ctx)).Max[*time.Time](ctx, "banned_until")
	return until, err
}

// checkBan refuses a booking while the member's bookings are suspended...
func checkBan(ctx context.Context, member models.User, box models.BoxSettings, self bool) error {
	if on, err := features.On(ctx, features.NoShows); err != nil || !on {
		return err
	}
	until, err := BannedUntil(ctx, member.ID)
	if err != nil || until == nil {
		return err
	}
	at := until.In(box.Location())
	if self {
		return refuse("Tes réservations sont suspendues jusqu'au %s à %s, après %d absences sans prévenir en %d jours. Passe à l'accueil si c'est une erreur.",
			FrenchDate(at), at.Format("15h04"), box.NoShowBanAfter, box.NoShowBanWindowDays)
	}
	return refuse("%s est suspendu(e) de réservation jusqu'au %s à %s pour absences répétées : lève une absence sur sa fiche, ou inscris-la de force",
		member.Name(), FrenchDate(at), at.Format("15h04"))
}

// RecentNoShows counts the member's absences that still count, over the box's window...
func RecentNoShows(ctx context.Context, userID int64) (int64, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	return countedNoShows(ctx, userID, date.Now(ctx), box)
}

func countedNoShows(ctx context.Context, userID int64, at time.Time, box models.BoxSettings) (int64, error) {
	n, err := model.Query[models.NoShow]().WhereEq("user_id", userID).WhereNull("waived_at").
		WhereGt("occurred_at", at.AddDate(0, 0, -int(box.NoShowBanWindowDays))).WhereLe("occurred_at", at).Count(ctx)
	return int64(n), err
}

// reviewBans ends the suspensions that no longer have enough absences behind them, after one of
// them was waived or corrected...
func reviewBans(ctx context.Context, userID int64) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	banning, err := model.Query[models.NoShow]().WhereEq("user_id", userID).WhereNull("waived_at").
		WhereGt("banned_until", date.Now(ctx)).Get(ctx)
	if err != nil {
		return err
	}
	for _, n := range banning {
		count, err := countedNoShows(ctx, userID, n.OccurredAt, box)
		if err != nil {
			return err
		}
		if box.NoShowBanAfter > 0 && count >= box.NoShowBanAfter {
			continue
		}
		if err := model.Update(ctx, &n, db.Values{"banned_until": nil}); err != nil {
			return err
		}
	}
	return nil
}

func giveSessionBack(ctx context.Context, booking models.Booking) error {
	if booking.SubscriptionID == nil {
		return nil
	}
	_, err := model.Query[models.Subscription]().WhereEq("id", *booking.SubscriptionID).WhereNotNull("sessions_left").
		Increment(ctx, "sessions_left", 1)
	return err
}

func cancelFee(ctx context.Context, noShow models.NoShow) error {
	if noShow.PaymentID == nil {
		return nil
	}
	fee, err := model.Find[models.Payment](ctx, *noShow.PaymentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil || (fee.Status != "pending" && fee.Status != "failed") {
		return err
	}
	return model.Update(ctx, &fee, db.Values{"status": "cancelled"})
}

// sessionKept leaves out of the quota the bookings whose absence gave the session back...
const sessionKept = "not exists (select 1 from no_shows where no_shows.booking_id = bookings.id and not no_shows.session_used)"

func allOn(ctx context.Context, flags ...features.Flag) (bool, error) {
	for _, flag := range flags {
		if on, err := features.On(ctx, flag); err != nil || !on {
			return false, err
		}
	}
	return true, nil
}
