// Package mediatags lets the team tag the members who are in a class photo, and untag them.
package mediatags

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	UserID int64 `json:"user_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required, rule.Exists("users", "id")))
}

func Store(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	id, _ := r.PathInt("media")
	m, err := actions.TeamMedia(me).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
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
	return support.Outcome(r, model.Delete(r, &tag), "Identification retirée")
}
