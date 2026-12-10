package actions

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/features"
	"app/models"
)

const (
	CheckinQR   = "qr"
	CheckinGeo  = "geo"
	CheckinDesk = "desk"

	// The QR code shown at the entrance changes every slot and works for two, so a photo of it
	// taken at the box stops working soon after...
	qrSlot = 5 * time.Minute
	// Below this, a phone's position says little about where it is...
	minAccuracyM = 100
)

var (
	ErrCheckinDisabled = refuse("Le pointage en autonomie n'est pas activé à la box")
	ErrQRDisabled      = refuse("Le pointage par QR code n'est pas activé à la box")
	ErrGeoDisabled     = refuse("Le pointage par géolocalisation n'est pas activé à la box")
	ErrQRExpired       = refuse("Ce QR code a expiré : scanne celui affiché à l'entrée de la box")
	ErrQRInvalid       = refuse("Ce QR code n'est pas valable : scanne celui affiché à l'entrée de la box")
	ErrNotBooked       = refuse("Tu n'es pas inscrit à ce cours")
	ErrWaitlistCheckin = refuse("Tu es sur liste d'attente : tu pourras pointer si une place se libère")
)

// CheckinQRCode is the link the QR code at the entrance holds right now, and until when it works...
func CheckinQRCode(ctx context.Context) (string, time.Time, error) {
	expires := date.Now(ctx).Truncate(qrSlot).Add(2 * qrSlot)
	link, err := urls.TemporarySignedRouteUntil(ctx, "checkin", expires)
	return link, expires, err
}

// VerifyQRCode checks the expiry and signature a member's phone read from the QR code...
func VerifyQRCode(ctx context.Context, expires, signature string) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	if on, err := features.On(ctx, features.Checkin); err != nil || !on {
		return cmp.Or(err, ErrCheckinDisabled)
	}
	if !box.CheckinQR {
		return ErrQRDisabled
	}
	page, err := urls.Route(ctx, "checkin")
	if err != nil {
		return err
	}
	link, err := url.Parse(page)
	if err != nil {
		return err
	}
	link.RawQuery = url.Values{"expires": {expires}, "signature": {signature}}.Encode()
	switch err := urls.Verify(ctx, link); {
	case errors.Is(err, urls.ErrExpired):
		return ErrQRExpired
	case errors.Is(err, urls.ErrInvalidSignature):
		return ErrQRInvalid
	default:
		return err
	}
}

// VerifyPosition checks that a member's phone is at the box, and knows it precisely enough...
func VerifyPosition(ctx context.Context, lat, lng, accuracy float64) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	if on, err := features.On(ctx, features.Checkin); err != nil || !on {
		return cmp.Or(err, ErrCheckinDisabled)
	}
	if !box.CheckinGeo {
		return ErrGeoDisabled
	}
	distance, ok := box.DistanceTo(lat, lng)
	if !ok {
		return ErrGeoDisabled
	}
	if limit := max(float64(box.CheckinRadiusM), minAccuracyM); accuracy > limit {
		return refuse("Position trop imprécise (± %.0f m) : active la localisation précise ou scanne le QR code de la box", accuracy)
	}
	if distance > float64(box.CheckinRadiusM) {
		return refuse("Tu sembles être à %s de la box : le pointage se fait sur place", metres(distance))
	}
	return nil
}

// CheckIn marks the member present at a class, whose check-in must be open. A member without a
// booking may book it there, under their formula's rules; a member already checked in is told so...
func CheckIn(ctx context.Context, class models.Class, member models.User, method string, book bool) (booking models.Booking, already bool, err error) {
	box, err := models.Box(ctx)
	if err != nil {
		return booking, false, err
	}
	if on, err := features.On(ctx, features.Checkin); err != nil || !on {
		return booking, false, cmp.Or(err, ErrCheckinDisabled)
	}
	if class.IsCancelled() {
		return booking, false, ErrClassCancelled
	}
	if err := CheckinOpen(ctx, class, box); err != nil {
		return booking, false, err
	}

	booking, err = model.Query[models.Booking]().WhereEq("class_id", class.ID).WhereEq("user_id", member.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).First(ctx)
	switch {
	case errors.Is(err, sql.ErrNoRows) && book:
		booking, err = BookMember(ctx, class, member, BookOptions{SelfService: true, OnSite: true})
		if err != nil || booking.Status == models.Waitlisted {
			return booking, false, err
		}
	case errors.Is(err, sql.ErrNoRows):
		return booking, false, ErrNotBooked
	case err != nil:
		return booking, false, err
	case booking.Status == models.Waitlisted:
		return booking, false, ErrWaitlistCheckin
	}
	if booking.CheckedInAt != nil {
		return booking, true, nil
	}

	now := date.Now(ctx)
	values := db.Values{"attendance": "present", "checked_in_at": now, "checkin_method": method}
	n, err := model.Query[models.Booking]().WhereEq("id", booking.ID).WhereNull("checked_in_at").Update(ctx, values)
	if err != nil {
		return booking, false, err
	}
	booking.CheckedInAt, booking.CheckinMethod = &now, &method
	return booking, n == 0, nil
}

// CheckinOpen refuses a check-in outside the class's window, saying when it opens or closed...
func CheckinOpen(ctx context.Context, class models.Class, box models.BoxSettings) error {
	now := date.Now(ctx)
	opens, closes := box.CheckinWindow(class)
	loc := box.Location()
	if now.Before(opens) {
		at := opens.In(loc)
		if date.Of(at) != date.TodayIn(ctx, loc) {
			return refuse("Le pointage de ce cours ouvre %s à %s", FrenchDate(at), at.Format("15h04"))
		}
		return refuse("Le pointage de ce cours ouvre à %s", at.Format("15h04"))
	}
	if now.After(closes) {
		return refuse("Le pointage de ce cours est fermé depuis %s", closes.In(loc).Format("15h04"))
	}
	return nil
}

func metres(d float64) string {
	if d >= 1000 {
		return strings.Replace(fmt.Sprintf("%.1f km", d/1000), ".", ",", 1)
	}
	return fmt.Sprintf("%.0f m", d)
}
