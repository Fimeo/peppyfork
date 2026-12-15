// Package trialrequests is the box's public trial form: anyone may ask for a trial session there,
// without an account, from a link on the box's website or social networks.
package trialrequests

import (
	"errors"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

type publicBox struct {
	Name        string `json:"name"`
	LogoURL     string `json:"logo_url"`
	Description string `json:"description"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Instagram   string `json:"instagram"`
	TrialPrice  int64  `json:"trial_price_cents"`
}

// trialClass is all the public sees of a class: no coach, no attendees...
type trialClass struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	SpotsLeft int64     `json:"spots_left"`
}

func Create(r *web.Request) *web.Response {
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	trials, err := actions.TrialClasses(r)
	if err != nil {
		return web.Fail(err)
	}
	found, err := trials.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classes := []trialClass{}
	for _, c := range found {
		booked := int64(0)
		if c.BookingsCount != nil {
			booked = int64(*c.BookingsCount)
		}
		if booked >= c.Capacity {
			continue
		}
		name := c.Title
		color := ""
		if c.ClassType != nil {
			color = c.ClassType.Color
			if name == "" {
				name = c.ClassType.Name
			}
		}
		classes = append(classes, trialClass{ID: c.ID, Name: name, Color: color, StartsAt: c.StartsAt, EndsAt: c.EndsAt, SpotsLeft: c.Capacity - booked})
	}
	address := box.Address
	if box.City != "" {
		address += ", " + box.Zip + " " + box.City
	}
	return inertia.Render("Trial/Form", inertia.Props{
		"box": publicBox{Name: box.Name, LogoURL: box.LogoURL(), Description: box.Description, Address: address,
			Phone: box.Phone, Email: box.Email, Instagram: box.Instagram, TrialPrice: box.TrialPriceCents},
		"classes": classes,
		"levels":  models.ProspectLevels,
	})
}

type Form struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email" transform:"lowercase"`
	Phone     string `json:"phone"`
	Level     string `json:"level"`
	Goal      string `json:"goal"`
	ClassID   *int64 `json:"class_id"`
	Consent   bool   `json:"consent"`
	// Website is a field people never see: only robots fill it in.
	Website string `json:"website"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(80)),
		rule.Field(&f.LastName, rule.Required, rule.Max(80)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^[+0-9 ().-]{6,30}$`)),
		rule.Field(&f.Level, rule.Required, rule.In("beginner", "active", "crossfit")),
		rule.Field(&f.Goal, rule.Max(1000)),
		rule.Field(&f.Consent, rule.Accepted),
	)
}

// A household or a gym's wifi may send a few requests; a robot gets stopped quickly...
var (
	hourly = rate.PerHour(5)
	daily  = rate.PerDay(20)
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Website != "" {
		return sent(r, form.FirstName)
	}
	if _, err := rate.Attempt(r, tenancy.Key(r, "trial-form:")+r.IP(), hourly, daily); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Trop de demandes envoyées depuis cette connexion. Réessaie plus tard ou appelle-nous."))
		}
		return web.Fail(err)
	}

	_, _, err = actions.RequestTrial(r, models.Prospect{FirstName: form.FirstName, LastName: form.LastName, Email: form.Email,
		Phone: form.Phone, Level: form.Level, Goal: form.Goal}, form.ClassID)
	if errors.Is(err, actions.ErrClassFull) {
		return web.Invalid("class_id", "Ce créneau vient d'être complet : choisis-en un autre.")
	}
	if errors.Is(err, actions.ErrAlreadyBooked) {
		return web.Invalid("class_id", "Tu es déjà inscrit(e) à ce créneau.")
	}
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("class_id", refusal.Message)
	}
	if err != nil {
		return web.Fail(err)
	}
	return sent(r, form.FirstName)
}

func sent(r *web.Request, firstName string) *web.Response {
	inertia.Flash(r, "trial_request", firstName)
	return web.Redirect("/essai")
}
