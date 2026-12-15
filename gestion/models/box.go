package models

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/tenancy"
)

type Notifications struct {
	BookingConfirmation bool `json:"booking_confirmation"`
	BookingCancelled    bool `json:"booking_cancelled"`
	WaitlistPromoted    bool `json:"waitlist_promoted"`
	ClassCancelled      bool `json:"class_cancelled"`
	ClassMoved          bool `json:"class_moved"`
	SubscriptionExpiry  bool `json:"subscription_expiry"`
	PaymentFailed       bool `json:"payment_failed"`
	NewFeedPost         bool `json:"new_feed_post"`
	Welcome             bool `json:"welcome"`
	LowStockAlert       bool `json:"low_stock_alert"`
	MediaTagged         bool `json:"media_tagged"`
}

type BoxSettings struct {
	ID                     int64                  `json:"id"`
	Slug                   string                 `json:"slug"`
	Name                   string                 `json:"name"`
	Description            string                 `json:"description" db:",default"`
	Address                string                 `json:"address" db:",default"`
	Zip                    string                 `json:"zip" db:",default"`
	City                   string                 `json:"city" db:",default"`
	Phone                  string                 `json:"phone" db:",default"`
	Email                  string                 `json:"email" db:",default"`
	Website                string                 `json:"website" db:",default"`
	Instagram              string                 `json:"instagram" db:",default"`
	LogoPath               string                 `json:"logo_path" db:",default"`
	Timezone               string                 `json:"timezone" db:",default"`
	BookingWindowDays      int64                  `json:"booking_window_days" db:",default"`
	CancellationHours      int64                  `json:"cancellation_hours" db:",default"`
	BookingClosesMinutes   int64                  `json:"booking_closes_minutes" db:",default"`
	WodReveal              string                 `json:"wod_reveal" db:",default"`
	PlanningPublication    string                 `json:"planning_publication" db:",default"`
	PlanningVisibleDays    int64                  `json:"planning_visible_days" db:",default"`
	PlanningPublishWeekday int64                  `json:"planning_publish_weekday" db:",default"`
	PlanningPublishTime    string                 `json:"planning_publish_time" db:",default"`
	BillingAnchor          string                 `json:"billing_anchor" db:",default"`
	WaitlistEnabled        bool                   `json:"waitlist_enabled" db:",default"`
	LateCancelUsesSession  bool                   `json:"late_cancel_uses_session" db:",default"`
	NoShowUsesSession      bool                   `json:"no_show_uses_session" db:",default"`
	NoShowFeeCents         int64                  `json:"no_show_fee_cents" db:",default"`
	NoShowBanAfter         int64                  `json:"no_show_ban_after" db:",default"`
	NoShowBanWindowDays    int64                  `json:"no_show_ban_window_days" db:",default"`
	NoShowBanDays          int64                  `json:"no_show_ban_days" db:",default"`
	DropinPriceCents       int64                  `json:"dropin_price_cents" db:",default"`
	TrialPriceCents        int64                  `json:"trial_price_cents" db:",default"`
	TrialsPerPerson        int64                  `json:"trials_per_person" db:",default"`
	Notifications          db.JSON[Notifications] `json:"notifications" db:",default"`
	CheckinQR              bool                   `json:"checkin_qr"`
	// CheckinRequired makes members who never checked in absent once the class ends; otherwise
	// the coach takes attendance.
	CheckinRequired      bool                   `json:"checkin_required" db:",default"`
	CheckinGeo           bool                   `json:"checkin_geo"`
	Latitude             *float64               `json:"latitude"`
	Longitude            *float64               `json:"longitude"`
	CheckinRadiusM       int64                  `json:"checkin_radius_m"`
	CheckinOpensMinutes  int64                  `json:"checkin_opens_minutes"`
	CheckinClosesMinutes int64                  `json:"checkin_closes_minutes"`
	PrimaryColor         string                 `json:"primary_color" db:",default"`
	SecondaryColor       string                 `json:"secondary_color" db:",default"`
	LegalName            string                 `json:"legal_name" db:",default"`
	LegalForm            string                 `json:"legal_form" db:",default"`
	Siret                string                 `json:"siret" db:",default"`
	VatNumber            string                 `json:"vat_number" db:",default"`
	VatExempt            bool                   `json:"vat_exempt" db:",default"`
	VatRateServices      int64                  `json:"vat_rate_services" db:",default"`
	VatRateGoods         int64                  `json:"vat_rate_goods" db:",default"`
	InvoiceFooter        string                 `json:"invoice_footer" db:",default"`
	InvoiceEmail         bool                   `json:"invoice_email" db:",default"`
	DunningSteps         db.JSON[[]DunningStep] `json:"dunning_steps" db:",default"`
	DunningSuspendDays   int64                  `json:"dunning_suspend_days" db:",default"`
	// StripeAccountID is the box's own Stripe account, connected to the platform's (Stripe Connect);
	// it takes payments once Stripe has verified it (StripeChargesEnabled).
	StripeAccountID      *string   `json:"stripe_account_id"`
	StripeChargesEnabled bool      `json:"stripe_charges_enabled" db:",default"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (BoxSettings) TableName() string { return "box_settings" }

// Creating names a new box after itself when it has no slug yet: "CrossFit Lyon" is crossfit-lyon,
// or crossfit-lyon-2 when that one is taken.
func (b *BoxSettings) Creating(ctx context.Context) error {
	if b.Slug != "" {
		return nil
	}
	base := str.Slug(str.ASCII(b.Name))
	if base == "" {
		base = "box"
	}
	for n := 1; ; n++ {
		slug := base
		if n > 1 {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		taken, err := model.Query[BoxSettings]().WhereEq("slug", slug).Exists(ctx)
		if err != nil {
			return err
		}
		if !taken {
			b.Slug = slug
			return nil
		}
	}
}

func (b BoxSettings) AuditLabel() string { return "Réglages de la box" }

func (b BoxSettings) Location() *time.Location {
	if loc, err := time.LoadLocation(b.Timezone); err == nil {
		return loc
	}
	return time.UTC
}

func (b BoxSettings) LogoURL() string {
	if b.LogoPath == "" {
		return ""
	}
	return "/storage/" + b.LogoPath
}

// Box returns the box the context acts for (see tenancy), cached because every page shows it. A
// context that acts for no box has none: sql.ErrNoRows.
func Box(ctx context.Context) (BoxSettings, error) {
	if _, ok := tenancy.ID(ctx); !ok {
		return BoxSettings{}, sql.ErrNoRows
	}
	return cache.Remember(ctx, tenancy.Key(ctx, "settings"), 10*time.Minute, FreshBox)
}

// FreshBox reads the context's box from the database, as a change to it needs.
func FreshBox(ctx context.Context) (BoxSettings, error) {
	id, ok := tenancy.ID(ctx)
	if !ok {
		return BoxSettings{}, sql.ErrNoRows
	}
	return model.Find[BoxSettings](ctx, id)
}

func ForgetBox(ctx context.Context) error {
	return cache.Forget(ctx, tenancy.Key(ctx, "settings"))
}

// RevealsWorkout tells whether members may see a day's session at now: as soon as it is
// published, from 18:00 the day before, or on the day itself...
func (b BoxSettings) RevealsWorkout(day date.Date, now time.Time) bool {
	return b.Reveals(b.WodReveal, day, now)
}

// Reveals is RevealsWorkout for a given rule. "after_class" depends on the day's classes: here it
// waits for the end of the day, see actions.WorkoutRevealed for the precise moment.
func (b BoxSettings) Reveals(rule string, day date.Date, now time.Time) bool {
	loc := b.Location()
	switch rule {
	case "after_class":
		return !now.Before(day.AddDays(1).In(loc))
	case "immediate":
		return true
	case "same_day":
		return !now.Before(day.In(loc))
	}
	return !now.Before(day.AddDays(-1).In(loc).Add(18 * time.Hour))
}

// PlanningVisibleUntil is the moment up to which members see the planning at now: a rolling number
// of days ahead, or week by week, the next week being published on a set day and time...
func (b BoxSettings) PlanningVisibleUntil(now time.Time) time.Time {
	loc := b.Location()
	today := date.Of(now.In(loc))
	if b.PlanningPublication != "weekly" {
		return today.AddDays(int(b.PlanningVisibleDays) + 1).In(loc)
	}
	monday := today.AddDays(1 - isoWeekday(today))
	if now.Before(b.weekPublication(monday)) {
		return monday.AddDays(7).In(loc)
	}
	return monday.AddDays(14).In(loc)
}

// NextPlanningPublication is when the next week appears for members, for a weekly publication...
func (b BoxSettings) NextPlanningPublication(now time.Time) *time.Time {
	if b.PlanningPublication != "weekly" {
		return nil
	}
	today := date.Of(now.In(b.Location()))
	at := b.weekPublication(today.AddDays(1 - isoWeekday(today)))
	if !now.Before(at) {
		at = at.AddDate(0, 0, 7)
	}
	return &at
}

func (b BoxSettings) weekPublication(monday date.Date) time.Time {
	loc := b.Location()
	day := monday.AddDays(int(b.PlanningPublishWeekday) - 1).In(loc)
	clock, err := time.Parse("15:04", b.PlanningPublishTime)
	if err != nil {
		clock = time.Date(0, 1, 1, 18, 0, 0, 0, time.UTC)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, loc)
}

// PlanningWeeksAhead is how many weeks of classes to keep generated so members never see a gap...
func (b BoxSettings) PlanningWeeksAhead() int {
	weeks := 4
	if b.PlanningPublication != "weekly" {
		weeks = max(weeks, int(b.PlanningVisibleDays)/7+2)
	}
	return weeks
}

// CheckinWindow is when members may check in to a class: some minutes before it starts until
// some minutes after...
func (b BoxSettings) CheckinWindow(c Class) (opens, closes time.Time) {
	return c.StartsAt.Add(-time.Duration(b.CheckinOpensMinutes) * time.Minute),
		c.StartsAt.Add(time.Duration(b.CheckinClosesMinutes) * time.Minute)
}

// DistanceTo is how far in metres a position is from the box, along the earth's surface. It is
// false while the box has not set where it is...
func (b BoxSettings) DistanceTo(lat, lng float64) (float64, bool) {
	if b.Latitude == nil || b.Longitude == nil {
		return 0, false
	}
	const earthRadius = 6371000.0
	rad := func(deg float64) float64 { return deg * math.Pi / 180 }
	dLat, dLng := rad(lat-*b.Latitude), rad(lng-*b.Longitude)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(rad(*b.Latitude))*math.Cos(rad(lat))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadius * math.Asin(math.Sqrt(h)), true
}

func isoWeekday(d date.Date) int {
	if w := int(d.Weekday()); w != 0 {
		return w
	}
	return 7
}

// The accent colours a box starts with, until it picks its own...
const (
	DefaultPrimaryColor   = "#d8ff3e"
	DefaultSecondaryColor = "#9db4ff"
)

// Theme is the box's colours as the interface uses them: the accent, the text that stays readable
// on it, the accent darkened enough to be read as text on the light background, and the second
// colour, darkened the same way...
type Theme struct {
	Primary     string `json:"primary"`
	PrimaryInk  string `json:"primary_ink"`
	PrimaryText string `json:"primary_text"`
	Secondary   string `json:"secondary"`
}

func (b BoxSettings) Theme() Theme {
	primary, secondary := b.PrimaryColor, b.SecondaryColor
	if !IsHexColor(primary) {
		primary = DefaultPrimaryColor
	}
	if !IsHexColor(secondary) {
		secondary = DefaultSecondaryColor
	}
	ink := "#0b0b0c"
	if luminance(primary) < 0.179 {
		ink = "#ffffff"
	}
	return Theme{Primary: primary, PrimaryInk: ink, PrimaryText: readable(primary), Secondary: readable(secondary)}
}

// readable darkens a colour until text in it reaches a 4.5:1 contrast on white (WCAG AA)...
func readable(hex string) string {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	r, g, b := float64(n>>16&0xff), float64(n>>8&0xff), float64(n&0xff)
	for {
		c := fmt.Sprintf("#%02x%02x%02x", int(r), int(g), int(b))
		if luminance(c) <= 0.183 {
			return c
		}
		r, g, b = r*0.92, g*0.92, b*0.92
	}
}

// IsHexColor tells a #rrggbb colour, the only form the box's colours take...
func IsHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 32)
	return err == nil
}

// luminance is the relative luminance of a #rrggbb colour, from 0 for black to 1 for white (WCAG).
func luminance(hex string) float64 {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	channel := func(v uint64) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(n>>16&0xff) + 0.7152*channel(n>>8&0xff) + 0.0722*channel(n&0xff)
}

// FeatureScope keys the box's optional features (see package features).
func (b *BoxSettings) FeatureScope() string { return feature.KeyOf("Box", b.ID) }
