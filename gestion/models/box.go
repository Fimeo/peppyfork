package models

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Notifications struct {
	BookingConfirmation bool `json:"booking_confirmation"`
	BookingCancelled    bool `json:"booking_cancelled"`
	WaitlistPromoted    bool `json:"waitlist_promoted"`
	ClassCancelled      bool `json:"class_cancelled"`
	SubscriptionExpiry  bool `json:"subscription_expiry"`
	PaymentFailed       bool `json:"payment_failed"`
	NewFeedPost         bool `json:"new_feed_post"`
	Welcome             bool `json:"welcome"`
	LowStockAlert       bool `json:"low_stock_alert"`
}

type BoxSettings struct {
	ID                    int64                  `json:"id"`
	Name                  string                 `json:"name"`
	Description           string                 `json:"description" db:",default"`
	Address               string                 `json:"address" db:",default"`
	Zip                   string                 `json:"zip" db:",default"`
	City                  string                 `json:"city" db:",default"`
	Phone                 string                 `json:"phone" db:",default"`
	Email                 string                 `json:"email" db:",default"`
	Website               string                 `json:"website" db:",default"`
	Instagram             string                 `json:"instagram" db:",default"`
	LogoPath              string                 `json:"logo_path" db:",default"`
	Timezone              string                 `json:"timezone" db:",default"`
	BookingWindowDays     int64                  `json:"booking_window_days" db:",default"`
	CancellationHours     int64                  `json:"cancellation_hours" db:",default"`
	BookingClosesMinutes  int64                  `json:"booking_closes_minutes" db:",default"`
	WodReveal             string                 `json:"wod_reveal" db:",default"`
	WaitlistEnabled       bool                   `json:"waitlist_enabled" db:",default"`
	LateCancelUsesSession bool                   `json:"late_cancel_uses_session" db:",default"`
	DropinPriceCents      int64                  `json:"dropin_price_cents" db:",default"`
	TrialPriceCents       int64                  `json:"trial_price_cents" db:",default"`
	Notifications         db.JSON[Notifications] `json:"notifications" db:",default"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
}

func (BoxSettings) TableName() string { return "box_settings" }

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

const boxCacheKey = "box:settings"

// Box returns the single box this installation manages, cached because every page shows it...
func Box(ctx context.Context) (BoxSettings, error) {
	return cache.Remember(ctx, boxCacheKey, 10*time.Minute, func(ctx context.Context) (BoxSettings, error) {
		return model.Query[BoxSettings]().OrderBy("id").First(ctx)
	})
}

func ForgetBox(ctx context.Context) error {
	return cache.Forget(ctx, boxCacheKey)
}

// RevealsWorkout tells whether members may see a day's session at now: as soon as it is
// published, from 18:00 the day before, or on the day itself...
func (b BoxSettings) RevealsWorkout(day date.Date, now time.Time) bool {
	loc := b.Location()
	switch b.WodReveal {
	case "immediate":
		return true
	case "same_day":
		return !now.Before(day.In(loc))
	}
	return !now.Before(day.AddDays(-1).In(loc).Add(18 * time.Hour))
}
