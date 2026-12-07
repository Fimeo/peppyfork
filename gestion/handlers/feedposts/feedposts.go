package feedposts

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/jobs"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.FeedPost]().With("author").OrderByRaw("pinned desc").Latest("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Communication/Feed", inertia.Props{"posts": posts})
}

type Form struct {
	Title         string `json:"title"`
	Body          string `json:"body"`
	Pinned        bool   `json:"pinned"`
	Published     bool   `json:"published"`
	NotifyMembers bool   `json:"notify_members"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Body, rule.Required, rule.Max(10000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	post := models.FeedPost{Title: form.Title, Body: form.Body, Pinned: form.Pinned, Published: form.Published,
		NotifyMembers: form.NotifyMembers, AuthorID: &models.CurrentUser(r).ID}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}
	return announce(r, post, "Publication ajoutée au feed")
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.FeedPost](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	wasPublished := post.Published
	if err := model.Update(r, &post, db.Values{"title": form.Title, "body": form.Body, "pinned": form.Pinned,
		"published": form.Published, "notify_members": form.NotifyMembers}); err != nil {
		return web.Fail(err)
	}
	if wasPublished {
		return support.Done(r, "Publication modifiée")
	}
	return announce(r, post, "Publication modifiée")
}

func announce(r *web.Request, post models.FeedPost, message string) *web.Response {
	if post.Published && post.NotifyMembers && post.NotifiedAt == nil {
		if _, err := queue.Dispatch(r, jobs.BroadcastFeedPost{PostID: post.ID}); err != nil {
			return web.Fail(err)
		}
		message += ", les adhérents sont prévenus par e-mail"
	}
	return support.Done(r, message)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.FeedPost](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &post), "Publication supprimée")
}
