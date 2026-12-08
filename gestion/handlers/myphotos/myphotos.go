// Package myphotos lets members add photos to a class they came to, and delete their own.
package myphotos

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Files   []*web.Upload `json:"files"`
	Caption string        `json:"caption"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Files, rule.Required, rule.Max(actions.MaxMemberPhotos), support.PhotoFiles()),
		rule.Field(&f.Caption, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CheckMemberPhotos(r, me.ID, class, len(form.Files)); err != nil {
		return support.Outcome(r, err, "")
	}
	base, err := actions.ClassMedia(r, class, me)
	if err != nil {
		return web.Fail(err)
	}
	base.Caption = form.Caption
	if err := support.StorePhotos(r, form.Files, base); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, "Merci pour les photos !")
}

func Destroy(r *web.Request) *web.Response {
	m, err := model.FromRoute[models.Media](r, "media")
	if err != nil {
		return web.Fail(err)
	}
	if m.UploadedByID == nil || *m.UploadedByID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := model.Delete(r, &m); err != nil {
		return web.Fail(err)
	}
	if err := m.DeleteFiles(r); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, "Photo supprimée")
}
