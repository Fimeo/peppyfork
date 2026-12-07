// Package myfeed is the box's news as a member reads it: only the posts meant for them.
package myfeed

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := visible(r).OrderByRaw("pinned desc").Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range posts {
		posts[i].Author = posts[i].Author.Card()
	}
	return inertia.Render("MySpace/Feed", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := visible(r).FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}
	post.Author = post.Author.Card()
	return inertia.Render("MySpace/Post", inertia.Props{"post": post})
}

func visible(r *web.Request) *model.Builder[models.FeedPost] {
	return model.Query[models.FeedPost]().With("author", "class.class_type").
		Scope(models.VisibleTo(models.CurrentUser(r).ID))
}
