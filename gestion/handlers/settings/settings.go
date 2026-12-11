package settings

import (
	"cmp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/handlers/support"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	box, err := model.Query[models.BoxSettings]().OrderBy("id").First(r)
	if err != nil {
		return web.Fail(err)
	}
	trialURL := strings.TrimRight(config.From(r).App.URL, "/") + "/essai"
	return inertia.Render("Settings/Box", inertia.Props{"box": box, "logoUrl": box.LogoURL(), "trialUrl": trialURL})
}

type Form struct {
	Name                  string               `json:"name"`
	Description           string               `json:"description"`
	Address               string               `json:"address"`
	Zip                   string               `json:"zip"`
	City                  string               `json:"city"`
	Phone                 string               `json:"phone"`
	Email                 string               `json:"email" transform:"lowercase"`
	Website               string               `json:"website"`
	Instagram             string               `json:"instagram"`
	Timezone              string               `json:"timezone"`
	BookingWindowDays     int64                `json:"booking_window_days"`
	CancellationHours     int64                `json:"cancellation_hours"`
	BookingClosesMinutes  int64                `json:"booking_closes_minutes"`
	WodReveal             string               `json:"wod_reveal"`
	PlanningPublication   string               `json:"planning_publication"`
	PlanningVisibleDays   int64                `json:"planning_visible_days"`
	PlanningPublishDay    int64                `json:"planning_publish_weekday"`
	PlanningPublishTime   string               `json:"planning_publish_time"`
	BillingAnchor         string               `json:"billing_anchor"`
	WaitlistEnabled       bool                 `json:"waitlist_enabled"`
	LateCancelUsesSession bool                 `json:"late_cancel_uses_session"`
	NoShowUsesSession     bool                 `json:"no_show_uses_session"`
	NoShowFeeCents        int64                `json:"no_show_fee_cents"`
	NoShowBanAfter        int64                `json:"no_show_ban_after"`
	NoShowBanWindowDays   int64                `json:"no_show_ban_window_days"`
	NoShowBanDays         int64                `json:"no_show_ban_days"`
	DropinPriceCents      int64                `json:"dropin_price_cents"`
	TrialPriceCents       int64                `json:"trial_price_cents"`
	TrialsPerPerson       int64                `json:"trials_per_person"`
	Notifications         models.Notifications `json:"notifications"`
	CheckinQR             bool                 `json:"checkin_qr"`
	CheckinRequired       bool                 `json:"checkin_required"`
	CheckinGeo            bool                 `json:"checkin_geo"`
	Latitude              *float64             `json:"latitude"`
	Longitude             *float64             `json:"longitude"`
	CheckinRadiusM        int64                `json:"checkin_radius_m"`
	CheckinOpensMinutes   int64                `json:"checkin_opens_minutes"`
	CheckinClosesMinutes  int64                `json:"checkin_closes_minutes"`
	PrimaryColor          string               `json:"primary_color"`
	SecondaryColor        string               `json:"secondary_color"`
	Logo                  *web.Upload          `json:"logo"`
	RemoveLogo            bool                 `json:"remove_logo"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Zip, rule.Max(10)),
		rule.Field(&f.City, rule.Max(80)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.Website, rule.Max(255)),
		rule.Field(&f.Instagram, rule.Max(80)),
		rule.Field(&f.Timezone, rule.Required, rule.In("Europe/Paris", "Europe/Brussels", "Europe/Zurich", "Europe/Luxembourg", "America/Montreal", "Indian/Reunion", "America/Martinique", "Pacific/Noumea")),
		rule.Field(&f.BookingWindowDays, rule.Between(1, 60)),
		rule.Field(&f.CancellationHours, rule.Between(0, 72)),
		rule.Field(&f.BookingClosesMinutes, rule.Between(0, 1440)),
		rule.Field(&f.WodReveal, rule.Required, rule.In(actions.RevealRules...)),
		rule.Field(&f.PlanningPublication, rule.Required, rule.In("rolling", "weekly")),
		rule.Field(&f.PlanningVisibleDays, rule.Between(0, 90)),
		rule.Field(&f.PlanningPublishDay, rule.Between(1, 7)),
		rule.Field(&f.PlanningPublishTime, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.BillingAnchor, rule.Required, rule.In(models.AnchorAnniversary, models.AnchorFirstOfMonth)),
		rule.Field(&f.DropinPriceCents, rule.Min(0)),
		rule.Field(&f.TrialPriceCents, rule.Min(0)),
		rule.Field(&f.TrialsPerPerson, rule.Between(0, 10)),
		rule.Field(&f.NoShowFeeCents, rule.Between(0, 100_000)),
		rule.Field(&f.NoShowBanAfter, rule.Between(0, 20)),
		rule.Field(&f.NoShowBanWindowDays, rule.When(f.NoShowBanAfter > 0, rule.Required), rule.Between(0, 365)),
		rule.Field(&f.NoShowBanDays, rule.When(f.NoShowBanAfter > 0, rule.Required), rule.Between(0, 90)),
		rule.Field(&f.Latitude, rule.When(f.CheckinGeo, rule.Required), rule.Between(-90.0, 90.0)),
		rule.Field(&f.Longitude, rule.When(f.CheckinGeo, rule.Required), rule.Between(-180.0, 180.0)),
		rule.Field(&f.CheckinRadiusM, rule.Between(20, 2000)),
		rule.Field(&f.CheckinOpensMinutes, rule.Between(0, 240)),
		rule.Field(&f.CheckinClosesMinutes, rule.Between(0, 240)),
		rule.Field(&f.PrimaryColor, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
		rule.Field(&f.SecondaryColor, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
		rule.Field(&f.Logo, rule.Mimes("png", "jpg", "jpeg", "webp"), rule.Max(2048)),
	)
}

func Update(r *web.Request) *web.Response {
	box, err := model.Query[models.BoxSettings]().OrderBy("id").First(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if checkin, err := features.On(r, features.Checkin); err != nil {
		return web.Fail(err)
	} else if checkin && !form.CheckinQR && !form.CheckinGeo {
		return web.Invalid("checkin_qr", "Choisis au moins une façon de pointer : QR code ou géolocalisation.")
	}
	values := db.Values{"name": form.Name, "description": form.Description, "address": form.Address, "zip": form.Zip,
		"city": form.City, "phone": form.Phone, "email": form.Email, "website": form.Website, "instagram": form.Instagram,
		"timezone": form.Timezone, "booking_window_days": form.BookingWindowDays, "cancellation_hours": form.CancellationHours,
		"booking_closes_minutes": form.BookingClosesMinutes, "wod_reveal": form.WodReveal,
		"planning_publication": form.PlanningPublication, "planning_visible_days": form.PlanningVisibleDays,
		"planning_publish_weekday": form.PlanningPublishDay, "planning_publish_time": form.PlanningPublishTime, "billing_anchor": form.BillingAnchor,
		"waitlist_enabled":         form.WaitlistEnabled,
		"late_cancel_uses_session": form.LateCancelUsesSession, "dropin_price_cents": form.DropinPriceCents,
		"trial_price_cents": form.TrialPriceCents, "trials_per_person": form.TrialsPerPerson, "notifications": db.NewJSON(form.Notifications),
		"checkin_required": form.CheckinRequired, "checkin_qr": form.CheckinQR, "checkin_geo": form.CheckinGeo,
		"latitude": form.Latitude, "longitude": form.Longitude, "checkin_radius_m": form.CheckinRadiusM,
		"checkin_opens_minutes": form.CheckinOpensMinutes, "checkin_closes_minutes": form.CheckinClosesMinutes,
		"no_show_uses_session": form.NoShowUsesSession, "no_show_fee_cents": form.NoShowFeeCents, "no_show_ban_after": form.NoShowBanAfter,
		"no_show_ban_window_days": cmp.Or(form.NoShowBanWindowDays, 30), "no_show_ban_days": cmp.Or(form.NoShowBanDays, 7)}
	values["primary_color"] = colorOr(form.PrimaryColor, models.DefaultPrimaryColor)
	values["secondary_color"] = colorOr(form.SecondaryColor, models.DefaultSecondaryColor)
	disk := storage.Use("public")
	if form.Logo != nil {
		path, err := form.Logo.Store(r, disk, "logos")
		if err != nil {
			return web.Fail(err)
		}
		values["logo_path"] = path
	} else if form.RemoveLogo {
		values["logo_path"] = ""
	}
	if err := model.Update(r, &box, values); err != nil {
		return web.Fail(err)
	}
	if err := models.ForgetBox(r); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, "Paramètres de la box enregistrés")
}

func colorOr(color, fallback string) string {
	if color == "" {
		return fallback
	}
	return strings.ToLower(color)
}
