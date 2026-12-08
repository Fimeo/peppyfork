// Package gallery shows the team every photo of the box, newest first, by day and class type.
package gallery

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Day  string `json:"jour"`
	Type *int64 `json:"type"`
}

// Filter narrows a gallery to a day and a class type, when the visitor chose them.
func (f Filters) Filter(q *model.Builder[models.Media]) *model.Builder[models.Media] {
	if day, err := date.Parse(f.Day); err == nil {
		q = q.WhereEq("media.date", day)
	}
	if f.Type != nil {
		q = q.WhereEq("media.class_type_id", *f.Type)
	}
	return q
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.Newest(filters.Filter(actions.TeamMedia(models.CurrentUser(r)))).Paginate(r, r.Page(48))
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.ClassType]().WhereEq("archived", false).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Gallery/Index", inertia.Props{
		"media": page.Map(func(m models.Media) actions.MediaItem {
			return actions.MediaItems([]models.Media{m}, models.CurrentUser(r))[0]
		}),
		"types":   types,
		"filters": filters,
	})
}
