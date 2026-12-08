package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	DiscountPercent = "percent"
	DiscountAmount  = "amount"
)

// PromoCode takes a share or an amount off the first payment of a formula...
type PromoCode struct {
	ID                    int64            `json:"id"`
	Code                  string           `json:"code"`
	Description           string           `json:"description" db:",default"`
	DiscountKind          string           `json:"discount_kind"`
	DiscountValue         int64            `json:"discount_value"`
	StartsOn              *date.Date       `json:"starts_on"`
	EndsOn                *date.Date       `json:"ends_on"`
	MaxUses               *int64           `json:"max_uses"`
	OncePerMember         bool             `json:"once_per_member"`
	FirstSubscriptionOnly bool             `json:"first_subscription_only"`
	OfferIDs              db.JSON[[]int64] `json:"offer_ids" db:"offer_ids,default"`
	Active                bool             `json:"active"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`

	Subscriptions      []Subscription `json:"subscriptions,omitzero" model:"has_many"`
	SubscriptionsCount *int           `json:"subscriptions_count,omitzero" model:"count"`
}

func (p PromoCode) AuditLabel() string { return "Code promo " + p.Code }

// Discount is what the code takes off amount, never more than amount itself.
func (p PromoCode) Discount(amount int64) int64 {
	off := p.DiscountValue
	if p.DiscountKind == DiscountPercent {
		off = (amount*p.DiscountValue + 50) / 100
	}
	return max(0, min(off, amount))
}

// CoversOffer tells whether the code applies to offer: every formula when it names none, or the
// formulas it names and the versions that replaced them since...
func (p PromoCode) CoversOffer(offer Offer, versions map[int64]int64) bool {
	ids := p.OfferIDs.V
	if len(ids) == 0 {
		return true
	}
	for _, id := range ids {
		for seen := 0; seen < 50; seen++ {
			if id == offer.ID {
				return true
			}
			next, ok := versions[id]
			if !ok {
				break
			}
			id = next
		}
	}
	return false
}
