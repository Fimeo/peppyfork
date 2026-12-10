// Package featuresettings lets the managers switch the box's optional features on and off, one by
// one, from the settings.
package featuresettings

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/handlers/support"
	"app/models"
)

type entry struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	About    string `json:"about"`
	On       bool   `json:"on"`
	Requires string `json:"requires,omitempty"`
}

func Index(r *web.Request) *web.Response {
	on, err := features.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]entry, 0, len(features.Catalogue))
	for _, info := range features.Catalogue {
		e := entry{Name: info.Flag.Name(), Label: info.Label, About: info.About, On: on[info.Flag.Name()]}
		if needed, ok := features.Requires[e.Name]; ok {
			e.Requires = needed.Name()
		}
		list = append(list, e)
	}
	return inertia.Render("Settings/Features", inertia.Props{"catalogue": list})
}

type Form struct {
	On bool `json:"on"`
}

func Update(r *web.Request) *web.Response {
	info, ok := features.Find(r.PathValue("feature"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	if needed, ok := features.Requires[info.Flag.Name()]; ok && form.On {
		if active, err := features.On(r, needed); err != nil {
			return web.Fail(err)
		} else if !active {
			needs, _ := features.Find(needed.Name())
			return support.Refuse(r, "Allume d'abord « "+needs.Label+" » : "+info.Label+" en a besoin.")
		}
	}
	scope := feature.For(&box)
	state, verb := "éteinte", "désactivée"
	if form.On {
		err, state, verb = scope.Activate(r, info.Flag), "allumée", "activée"
	} else {
		err = scope.Deactivate(r, info.Flag)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Record(r, "updated", "feature", 0, "Fonctionnalité « "+info.Label+" » "+verb,
		map[string]models.Change{info.Flag.Name(): {Old: !form.On, New: form.On}}); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, info.Label+" : "+state)
}
