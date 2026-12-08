// Package mypurchases is a member buying in their space: a formula, a drop-in or their trial
// session, then sent to the payment page...
package mypurchases

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Kind    string `json:"kind"`
	OfferID int64  `json:"offer_id"`
	ClassID int64  `json:"class_id"`
	Code    string `json:"code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("offer", "dropin", "trial")),
		rule.Field(&f.OfferID, rule.When(f.Kind == "offer", rule.Required, rule.Exists("offers", "id"))),
		rule.Field(&f.ClassID, rule.When(f.Kind != "offer", rule.Required, rule.Exists("classes", "id"))),
		rule.Field(&f.Code, rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	me := *models.CurrentUser(r)
	var link, done string
	if form.Kind == "offer" {
		offer, err := model.Find[models.Offer](r, form.OfferID)
		if err != nil {
			return web.Fail(err)
		}
		link, err = actions.BuyOffer(r, me, offer, form.Code)
		if err != nil {
			return support.Outcome(r, err, "")
		}
		done = "Formule " + offer.Name + " active, bon entraînement !"
	} else {
		class, err := model.Query[models.Class]().With("class_type").Find(r, form.ClassID)
		if err != nil {
			return web.Fail(err)
		}
		link, err = actions.BuyClass(r, me, class, form.Kind)
		if err != nil {
			return support.Outcome(r, err, "")
		}
		done = "C'est réservé, à bientôt à la box !"
	}
	if link == "" {
		return support.Done(r, done)
	}
	return inertia.Location(link)
}
