// Package box is the box as its members see it: where it is, how to reach it, its colours, the
// booking and check-in rules, and its coaches.
package box

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/features"
	"app/handlers/api"
	"app/handlers/api/tokens"
	"app/models"
)

type Rules struct {
	BookingWindowDays       int64      `json:"booking_window_days"`
	BookingClosesMinutes    int64      `json:"booking_closes_minutes"`
	CancellationHours       int64      `json:"cancellation_hours"`
	WaitlistEnabled         bool       `json:"waitlist_enabled"`
	LateCancelUsesSession   bool       `json:"late_cancel_uses_session"`
	NoShowUsesSession       bool       `json:"no_show_uses_session"`
	NoShowFeeCents          int64      `json:"no_show_fee_cents"`
	WodReveal               string     `json:"wod_reveal"`
	PlanningVisibleUntil    time.Time  `json:"planning_visible_until"`
	NextPlanningPublication *time.Time `json:"next_planning_publication"`
}

type Checkin struct {
	Enabled       bool  `json:"enabled"`
	QR            bool  `json:"qr"`
	Geo           bool  `json:"geo"`
	Required      bool  `json:"required"`
	OpensMinutes  int64 `json:"opens_minutes"`
	ClosesMinutes int64 `json:"closes_minutes"`
}

type Box struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	LogoURL     string        `json:"logo_url"`
	Address     string        `json:"address"`
	Zip         string        `json:"zip"`
	City        string        `json:"city"`
	Phone       string        `json:"phone"`
	Email       string        `json:"email"`
	Website     string        `json:"website"`
	Instagram   string        `json:"instagram"`
	Latitude    *float64      `json:"latitude"`
	Longitude   *float64      `json:"longitude"`
	Timezone    string        `json:"timezone"`
	Theme       models.Theme  `json:"theme"`
	Rules       Rules         `json:"rules"`
	Checkin     Checkin       `json:"checkin"`
	Coaches     []*api.Person `json:"coaches"`
}

func Show(r *web.Request) *web.Response {
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	checkin, err := features.On(r, features.Checkin)
	if err != nil {
		return web.Fail(err)
	}
	coaches, err := team(r)
	if err != nil {
		return web.Fail(err)
	}
	logo := box.LogoURL()
	if logo != "" {
		logo = r.Root() + logo
	}
	now := date.Now(r)
	return web.JSON(Box{
		Name: box.Name, Description: box.Description, LogoURL: logo, Address: box.Address, Zip: box.Zip, City: box.City,
		Phone: box.Phone, Email: box.Email, Website: box.Website, Instagram: box.Instagram,
		Latitude: box.Latitude, Longitude: box.Longitude, Timezone: box.Location().String(), Theme: box.Theme(),
		Rules: Rules{
			BookingWindowDays: box.BookingWindowDays, BookingClosesMinutes: box.BookingClosesMinutes,
			CancellationHours: box.CancellationHours, WaitlistEnabled: box.WaitlistEnabled,
			LateCancelUsesSession: box.LateCancelUsesSession, NoShowUsesSession: box.NoShowUsesSession,
			NoShowFeeCents: box.NoShowFeeCents, WodReveal: box.WodReveal,
			PlanningVisibleUntil: box.PlanningVisibleUntil(now).UTC(), NextPlanningPublication: utc(box.NextPlanningPublication(now)),
		},
		Checkin: Checkin{
			Enabled: checkin, QR: box.CheckinQR, Geo: box.CheckinGeo && box.Latitude != nil,
			Required: box.CheckinRequired, OpensMinutes: box.CheckinOpensMinutes, ClosesMinutes: box.CheckinClosesMinutes,
		},
		Coaches: coaches,
	})
}

// team lists the box's staff to a signed-in member only: the box's card is public, its team is not.
func team(r *web.Request) ([]*api.Person, error) {
	coaches := []*api.Person{}
	member, err := tokens.User(r)
	if err != nil || member == nil {
		return coaches, err
	}
	staff, err := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("first_name").Get(r)
	if err != nil {
		return nil, err
	}
	for i := range staff {
		coaches = append(coaches, api.PersonOf(&staff[i]))
	}
	return coaches, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
