// Package mygallery shows a member the box's photos they may see, newest first, by day and class
// type, or only those they are tagged in.
package mygallery

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/gallery"
	"app/models"
)

type Filters struct {
	gallery.Filters
	Mine bool `json:"mes"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	q, err := actions.MemberMedia(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	q = filters.Filter(q)
	if filters.Mine {
		q = q.WhereRaw("media.id in (select media_id from media_tags where user_id = ?)", me.ID)
	}
	page, err := actions.Newest(q).Paginate(r, r.Page(48))
	if err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.ClassType]().WhereEq("archived", false).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Gallery", inertia.Props{
		"media": page.Map(func(m models.Media) actions.MediaItem {
			return actions.MediaItems([]models.Media{m}, models.CurrentUser(r))[0]
		}),
		"types":   types,
		"filters": filters,
		"me":      me.ID,
	})
}
