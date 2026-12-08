// Package membernotes lets the team keep notes on a member's file, for everyone on the team or
// for the managers only...
package membernotes

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Form struct {
	Body       string `json:"body"`
	Pinned     bool   `json:"pinned"`
	Visibility string `json:"visibility"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.NoteForTeam, models.NoteForManagers)),
	)
}

func Store(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	note := models.MemberNote{MemberID: member.ID, AuthorID: &models.CurrentUser(r).ID, Body: form.Body,
		Pinned: form.Pinned, Visibility: form.Visibility, Member: &member}
	return support.Outcome(r, model.Create(r, &note), "Note ajoutée")
}

func Update(r *web.Request) *web.Response {
	note, err := model.Query[models.MemberNote]().With("member").FromRoute(r, "note")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditMemberNote(note)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &note, db.Values{"body": form.Body, "pinned": form.Pinned, "visibility": form.Visibility})
	return support.Outcome(r, err, "Note modifiée")
}

func Destroy(r *web.Request) *web.Response {
	note, err := model.Query[models.MemberNote]().With("member").FromRoute(r, "note")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditMemberNote(note)); err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &note), "Note supprimée")
}
