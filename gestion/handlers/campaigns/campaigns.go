package campaigns

import (
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
)

type Form struct {
	Segment string `json:"segment"`
	OfferID int64  `json:"offer_id"`
	Subject string `json:"subject"`
	Message string `json:"message"`
	Preview bool   `json:"preview"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Segment, rule.Required, rule.In("active", "inactive", "past_due", "offer", "staff")),
		rule.Field(&f.Subject, rule.Required, rule.Max(150)),
		rule.Field(&f.Message, rule.Required, rule.Max(10000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	count, err := actions.SendCampaign(r, actions.Audience{Segment: form.Segment, OfferID: form.OfferID}, form.Subject, form.Message)
	return support.Outcome(r, err, fmt.Sprintf("E-mail envoyé à %d personne(s)", count))
}
