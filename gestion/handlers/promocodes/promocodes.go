// Package promocodes is the box's promo codes: what they take off, when, for which formulas and
// how many times...
package promocodes

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	codes, err := model.Query[models.PromoCode]().
		WithCountQuery("subscriptions", func(q *model.Builder[models.Subscription]) *model.Builder[models.Subscription] {
			return q.WhereNe("status", models.Pending)
		}).OrderByDesc("active").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	offers, err := model.Query[models.Offer]().WhereEq("active", true).WhereIn("kind", []models.OfferKind{models.Membership, models.Pack}).
		OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Offers/PromoCodes", inertia.Props{"codes": codes, "offers": offers})
}

type Form struct {
	Code                  string     `json:"code" transform:"uppercase"`
	Description           string     `json:"description"`
	DiscountKind          string     `json:"discount_kind"`
	DiscountValue         int64      `json:"discount_value"`
	StartsOn              *date.Date `json:"starts_on"`
	EndsOn                *date.Date `json:"ends_on"`
	MaxUses               *int64     `json:"max_uses"`
	OncePerMember         bool       `json:"once_per_member"`
	FirstSubscriptionOnly bool       `json:"first_subscription_only"`
	OfferIDs              []int64    `json:"offer_ids"`
	Active                bool       `json:"active"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := rule.Unique("promo_codes", "code")
	if id, err := r.PathInt("promo"); err == nil {
		unique = unique.Ignore(id)
	}
	maxValue := int64(1_000_000)
	if f.DiscountKind == models.DiscountPercent {
		maxValue = 100
	}
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Regex(`^[A-Za-z0-9_-]{3,40}$`), unique),
		rule.Field(&f.Description, rule.Max(255)),
		rule.Field(&f.DiscountKind, rule.Required, rule.In(models.DiscountPercent, models.DiscountAmount)),
		rule.Field(&f.DiscountValue, rule.Required, rule.Between(1, maxValue)),
		rule.Field(&f.MaxUses, rule.Min(1)),
		rule.Field(&f.OfferIDs, rule.Each(rule.Exists("offers", "id"))),
	), nil
}

func (f Form) Values() db.Values {
	return db.Values{"code": f.Code, "description": f.Description, "discount_kind": f.DiscountKind,
		"discount_value": f.DiscountValue, "starts_on": f.StartsOn, "ends_on": f.EndsOn, "max_uses": f.MaxUses,
		"once_per_member": f.OncePerMember, "first_subscription_only": f.FirstSubscriptionOnly,
		"offer_ids": db.NewJSON(f.offerIDs()), "active": f.Active}
}

func (f Form) offerIDs() []int64 {
	if f.OfferIDs == nil {
		return []int64{}
	}
	return f.OfferIDs
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StartsOn != nil && form.EndsOn != nil && form.EndsOn.Before(*form.StartsOn) {
		return support.Refuse(r, "La fin de validité doit suivre son début")
	}
	promo := models.PromoCode{Code: form.Code, Description: form.Description, DiscountKind: form.DiscountKind,
		DiscountValue: form.DiscountValue, StartsOn: form.StartsOn, EndsOn: form.EndsOn, MaxUses: form.MaxUses,
		OncePerMember: form.OncePerMember, FirstSubscriptionOnly: form.FirstSubscriptionOnly,
		OfferIDs: db.NewJSON(form.offerIDs()), Active: form.Active}
	err = model.Create(r, &promo)
	return support.Outcome(r, err, "Code promo "+form.Code+" créé")
}

func Update(r *web.Request) *web.Response {
	promo, err := model.FromRoute[models.PromoCode](r, "promo")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.StartsOn != nil && form.EndsOn != nil && form.EndsOn.Before(*form.StartsOn) {
		return support.Refuse(r, "La fin de validité doit suivre son début")
	}
	return support.Outcome(r, model.Update(r, &promo, form.Values()), "Code promo "+form.Code+" modifié")
}
