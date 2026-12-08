package bookings

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	UserID int64 `json:"user_id"`
	Force  bool  `json:"force"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required, rule.Exists("users", "id")))
}

func Store(r *web.Request) *web.Response {
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	member, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}
	booking, err := actions.BookMember(r, class, member, actions.BookOptions{Force: form.Force})
	message := member.FirstName + " est inscrit(e)"
	if err == nil && booking.Status == models.Waitlisted {
		message = member.FirstName + " est sur liste d'attente"
	}
	return support.Outcome(r, err, message)
}

type Change struct {
	Attendance validation.Sometimes[*string] `json:"attendance"`
	Paid       validation.Sometimes[bool]    `json:"paid"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Attendance, rule.In("present", "absent")))
}

func Update(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{"attendance": form.Attendance, "paid": form.Paid}
	if attendance, ok := form.Attendance.Get(); ok {
		present := attendance != nil && *attendance == "present"
		switch {
		case present && booking.CheckedInAt == nil:
			values["checked_in_at"], values["checkin_method"] = date.Now(r), actions.CheckinDesk
		case !present:
			values["checked_in_at"], values["checkin_method"] = nil, nil
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &booking, values); err != nil {
			return err
		}
		if attendance, ok := form.Attendance.Get(); ok && attendance != nil && *attendance == "present" {
			return actions.TrialAttended(ctx, booking)
		}
		return nil
	})
	return support.Outcome(r, err, "Enregistré")
}

type Cancellation struct {
	Late   bool `json:"tardive"`
	Notify bool `json:"prevenir"`
}

func Destroy(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.Booking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Query[Cancellation]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.CancelBooking(r, booking, form.Late, form.Notify), "Inscription annulée")
}
