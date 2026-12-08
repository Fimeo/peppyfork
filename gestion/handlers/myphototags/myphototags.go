// Package myphototags lets members tag the people who came to a class with them on its photos,
// and take their own name off a photo.
package myphototags

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/mediatags"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	q, err := actions.MemberMedia(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	id, _ := r.PathInt("media")
	m, err := q.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[mediatags.Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.TagMember(r, m, form.UserID, me), "Personne identifiée")
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.MediaTag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}
	if tag.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	return support.Outcome(r, model.Delete(r, &tag), "Tu n'es plus identifié(e) sur cette photo")
}
