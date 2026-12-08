// Package posts is the box's news through the API: only the posts meant for the member.
package posts

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
)

type ClassRef struct {
	ID       int64     `json:"id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
}

type Post struct {
	ID        int64       `json:"id"`
	Title     string      `json:"title"`
	Body      string      `json:"body"`
	Pinned    bool        `json:"pinned"`
	CreatedAt time.Time   `json:"created_at"`
	Author    *api.Person `json:"author"`
	Class     *ClassRef   `json:"class"`
}

func Index(r *web.Request) *web.Response {
	found, err := model.Query[models.FeedPost]().With("author", "class.class_type").
		Scope(models.VisibleTo(models.CurrentUser(r).ID)).OrderByRaw("pinned desc").Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]Post, len(found))
	for i, p := range found {
		list[i] = Post{ID: p.ID, Title: p.Title, Body: p.Body, Pinned: p.Pinned, CreatedAt: p.CreatedAt, Author: api.PersonOf(p.Author)}
		if p.Class != nil {
			c := api.ClassOf(*p.Class)
			list[i].Class = &ClassRef{ID: c.ID, Title: c.Title, StartsAt: c.StartsAt}
		}
	}
	return web.JSON(map[string]any{"data": list})
}
