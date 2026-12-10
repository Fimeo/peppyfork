// Package profile is the signed-in member as the API shows them: their account, and what their
// formula allows today.
package profile

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/api/subscriptions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	current, err := actions.MembershipAt(r, me.ID, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}
	shown := membership{Membership: current}
	if sub := current.Subscription; sub != nil {
		shown.Subscription = new(subscriptions.Of(*sub))
	}
	return web.JSON(map[string]any{"user": api.ProfileOf(*me), "membership": shown})
}

// membership is what the member's formula allows, its formula shown as the API shows formulas...
type membership struct {
	actions.Membership
	Subscription *subscriptions.Subscription `json:"subscription"`
}
