// Package media lets the team add photos to a class or a WOD, caption them, choose who sees
// them, and delete them.
package media

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type StoreForm struct {
	ClassID    *int64                 `json:"class_id"`
	WorkoutID  *int64                 `json:"workout_id"`
	Files      []*web.Upload          `json:"files"`
	Caption    string                 `json:"caption"`
	Visibility models.MediaVisibility `json:"visibility"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClassID, rule.When(f.WorkoutID == nil, rule.Required), rule.Exists("classes", "id")),
		rule.Field(&f.WorkoutID, rule.When(f.ClassID != nil, rule.Prohibited), rule.Exists("workouts", "id")),
		rule.Field(&f.Files, rule.Required, rule.Max(20), support.PhotoFiles()),
		rule.Field(&f.Caption, rule.Max(500)),
		rule.Field(&f.Visibility, rule.In(models.MediaMembers, models.MediaStaff)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	var base models.Media
	if form.ClassID != nil {
		class, err := model.Find[models.Class](r, *form.ClassID)
		if err != nil {
			return web.Fail(err)
		}
		if base, err = actions.ClassMedia(r, class, me); err != nil {
			return web.Fail(err)
		}
	} else {
		w, err := model.Find[models.Workout](r, *form.WorkoutID)
		if err != nil {
			return web.Fail(err)
		}
		if !me.IsAdmin() && w.Visibility == models.WorkoutDraft && (w.AuthorID == nil || *w.AuthorID != me.ID) {
			return web.Abort(http.StatusNotFound)
		}
		base = actions.WorkoutMedia(w, me)
	}
	base.Caption = form.Caption
	if form.Visibility != "" {
		base.Visibility = form.Visibility
	}
	if err := support.StorePhotos(r, form.Files, base); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, photosAdded(len(form.Files)))
}

func photosAdded(n int) string {
	if n == 1 {
		return "Photo ajoutée"
	}
	return "Photos ajoutées"
}

type UpdateForm struct {
	Caption    string                 `json:"caption"`
	Visibility models.MediaVisibility `json:"visibility"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Caption, rule.Max(500)),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.MediaMembers, models.MediaStaff)),
	)
}

func Update(r *web.Request) *web.Response {
	m, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &m, db.Values{"caption": form.Caption, "visibility": form.Visibility}), "Photo mise à jour")
}

func Destroy(r *web.Request) *web.Response {
	m, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.CanDeleteMedia(models.CurrentUser(r), m, m.UploadedBy) {
		return support.Refuse(r, "Un coach ne supprime que ses photos et celles des adhérents")
	}
	if err := model.Delete(r, &m); err != nil {
		return web.Fail(err)
	}
	if err := m.DeleteFiles(r); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, "Photo supprimée")
}

// find reads the photo of the route as the team member may see it.
func find(r *web.Request) (models.Media, error) {
	id, _ := r.PathInt("media")
	return actions.TeamMedia(models.CurrentUser(r)).With("uploaded_by", "class_type").Find(r, id)
}
