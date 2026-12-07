package emails

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Definition struct {
	Key          string   `json:"key"`
	Label        string   `json:"label"`
	Setting      string   `json:"setting"`
	Placeholders []string `json:"placeholders"`
}

type Filters struct {
	Status string `json:"statut"`
	Q      string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.EnsureTemplates(r); err != nil {
		return web.Fail(err)
	}
	templates, err := model.Query[models.EmailTemplate]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.SentEmail]()
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Q != "" {
		q = q.WhereRaw("(to_email ilike ? or subject ilike ?)", "%"+filters.Q+"%", "%"+filters.Q+"%")
	}
	sent, err := q.Latest("id").Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	definitions := make([]Definition, 0, len(actions.DefaultTemplates))
	for _, d := range actions.DefaultTemplates {
		definitions = append(definitions, Definition{Key: d.Key, Label: d.Label, Setting: d.Setting, Placeholders: d.Placeholder})
	}
	offers, err := model.Query[models.Offer]().WhereEq("active", true).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Communication/Emails", inertia.Props{
		"templates": templates, "definitions": definitions, "sent": sent, "filters": filters, "offers": offers,
	})
}
