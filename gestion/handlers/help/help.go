// Package help is the guide of the app for the signed-in team and members: every feature, and the
// usual journeys step by step with screenshots of the demo box.
package help

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/features"
	"app/models"
)

type Feature struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	About string `json:"about"`
	On    bool   `json:"on"`
}

func Index(r *web.Request) *web.Response {
	on, err := features.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	audience := "member"
	if models.CurrentUser(r).IsStaff() {
		audience = "team"
	}
	catalogue := make([]Feature, len(features.Catalogue))
	for i, info := range features.Catalogue {
		catalogue[i] = Feature{Name: info.Flag.Name(), Label: info.Label, About: info.About, On: on[info.Flag.Name()]}
	}
	return inertia.Render("Help/Index", inertia.Props{"audience": audience, "catalogue": catalogue})
}
