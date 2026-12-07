// Package checkins lets members check in on their own at the box, by scanning the QR code at the
// entrance or from their phone's position, to a class whose check-in is open (even while the one
// before is still running), booking it there when they had not...
package checkins

import (
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// QRCode is what the QR code at the entrance carries, as its signed link's query...
type QRCode struct {
	Expires   string `json:"expires"`
	Signature string `json:"signature"`
}

// Slot is one of the day's classes, with the member's booking and its check-in window...
type Slot struct {
	models.Class
	Booking *models.Booking `json:"booking"`
	Opens   time.Time       `json:"checkin_opens_at"`
	Closes  time.Time       `json:"checkin_closes_at"`
	Open    bool            `json:"checkin_open"`
}

func Index(r *web.Request) *web.Response {
	scanned, err := r.Query[QRCode]()
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	var qr *QRCode
	qrError := ""
	if scanned.Signature != "" {
		err := actions.VerifyQRCode(r, scanned.Expires, scanned.Signature)
		refusal, refused := errors.AsType[actions.Refusal](err)
		switch {
		case err == nil:
			qr = &scanned
		case refused:
			qrError = refusal.Message
		default:
			return web.Fail(err)
		}
	}
	slots, err := daySlots(r, box)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Checkin", inertia.Props{
		"checkin": map[string]any{
			"enabled": box.CheckinEnabled, "qr": box.CheckinQR, "geo": box.CheckinGeo && box.Latitude != nil,
			"opens_minutes": box.CheckinOpensMinutes, "closes_minutes": box.CheckinClosesMinutes,
		},
		"qr": qr, "qr_error": qrError, "slots": slots,
	})
}

type Form struct {
	ClassID   int64    `json:"class_id"`
	Method    string   `json:"method"`
	Book      bool     `json:"book"`
	Expires   string   `json:"expires"`
	Signature string   `json:"signature"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	Accuracy  *float64 `json:"accuracy"`
}

func (f *Form) Rules() validation.Rules {
	geo := f.Method == actions.CheckinGeo
	return validation.For(f,
		rule.Field(&f.ClassID, rule.Required, rule.Exists("classes", "id")),
		rule.Field(&f.Method, rule.Required, rule.In(actions.CheckinQR, actions.CheckinGeo)),
		rule.Field(&f.Signature, rule.When(f.Method == actions.CheckinQR, rule.Required)),
		rule.Field(&f.Latitude, rule.When(geo, rule.Required), rule.Between(-90.0, 90.0)),
		rule.Field(&f.Longitude, rule.When(geo, rule.Required), rule.Between(-180.0, 180.0)),
		rule.Field(&f.Accuracy, rule.When(geo, rule.Required), rule.Min(0.0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Method == actions.CheckinQR {
		err = actions.VerifyQRCode(r, form.Expires, form.Signature)
	} else {
		err = actions.VerifyPosition(r, *form.Latitude, *form.Longitude, *form.Accuracy)
	}
	if err != nil {
		return support.Outcome(r, err, "")
	}
	class, err := model.Query[models.Class]().With("class_type").Find(r, form.ClassID)
	if err != nil {
		return web.Fail(err)
	}
	booking, already, err := actions.CheckIn(r, class, *models.CurrentUser(r), form.Method, form.Book)
	message := "Présence validée, bonne séance !"
	switch {
	case err != nil:
	case booking.Status == models.Waitlisted:
		message = "Cours complet : tu es sur la liste d'attente, tu pourras pointer si une place se libère"
	case already:
		message = "C'est déjà noté : tu as pointé à " + booking.CheckedInAt.In(support.Location(r)).Format("15h04")
	}
	return support.Outcome(r, err, message)
}

// daySlots are the day's classes the member may still check in to or book...
func daySlots(r *web.Request, box models.BoxSettings) ([]Slot, error) {
	loc := box.Location()
	today := date.TodayIn(r, loc)
	now := date.Now(r)
	classes, err := model.Query[models.Class]().With("class_type").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).
		WhereGe("starts_at", today.In(loc)).WhereLt("starts_at", today.AddDays(1).In(loc)).
		WhereGe("starts_at", now.Add(-time.Duration(box.CheckinClosesMinutes)*time.Minute)).
		WhereNull("cancelled_at").OrderBy("starts_at").Get(r)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(classes))
	for i, c := range classes {
		ids[i] = c.ID
	}
	mine, err := model.Query[models.Booking]().WhereEq("user_id", models.CurrentUser(r).ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).WhereIn("class_id", ids).Get(r)
	if err != nil {
		return nil, err
	}
	slots := make([]Slot, len(classes))
	for i, c := range classes {
		opens, closes := box.CheckinWindow(c)
		slots[i] = Slot{Class: c, Opens: opens, Closes: closes, Open: !now.Before(opens) && !now.After(closes)}
		for _, b := range mine {
			if b.ClassID == c.ID {
				slots[i].Booking = &b
			}
		}
	}
	return slots, nil
}
