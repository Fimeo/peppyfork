// Package myoffers is the members' shop: the formulas the box sells online, a drop-in on a class
// and the trial session, priced with the promo code they typed...
package myoffers

import (
	"errors"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Code string `json:"code"`
}

// Item is a formula for sale with what the member would pay for it today.
type Item struct {
	Offer models.Offer  `json:"offer"`
	Quote actions.Quote `json:"quote"`
	// PromoError tells why the code typed does not apply to this formula.
	PromoError string `json:"promo_error,omitempty"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	me := *models.CurrentUser(r)
	code := actions.NormalizeCode(filters.Code)
	offers, err := model.Query[models.Offer]().WhereEq("active", true).WhereEq("sold_online", true).
		OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	hadTrial, err := actions.HadTrial(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	if hadTrial {
		offers = slices.DeleteFunc(offers, func(o models.Offer) bool { return o.Kind == models.Trial })
	}
	items := make([]Item, len(offers))
	for i, offer := range offers {
		items[i].Offer = offer
		var promo *models.PromoCode
		if code != "" {
			found, err := actions.PromoFor(r, code, me, offer)
			if refusal, ok := errors.AsType[actions.Refusal](err); ok {
				items[i].PromoError = refusal.Message
			} else if err != nil {
				return web.Fail(err)
			} else {
				promo = &found
			}
		}
		if items[i].Quote, err = actions.QuoteOffer(r, me, offer, promo); err != nil {
			return web.Fail(err)
		}
	}

	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	until := box.PlanningVisibleUntil(now)
	if limit := now.AddDate(0, 0, 14); limit.Before(until) {
		until = limit
	}
	classes, err := model.Query[models.Class]().With("class_type").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).
		WhereNull("cancelled_at").WhereGt("starts_at", now).
		WhereLt("starts_at", until).
		OrderBy("starts_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range classes {
		classes[i] = classes[i].ForMembers()
	}
	return inertia.Render("MySpace/Shop", inertia.Props{
		"items": items, "code": code, "classes": classes, "can_trial": !hadTrial,
		"prices": map[string]int64{"dropin": box.DropinPriceCents, "trial": box.TrialPriceCents},
	})
}
