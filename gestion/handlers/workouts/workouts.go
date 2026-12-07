package workouts

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Week string `json:"semaine"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	monday := support.WeekStart(r, filters.Week)
	query := model.Query[models.Workout]().With("class_type", "author").
		WhereGe("date", monday).WhereLt("date", monday.AddDays(7))
	if user := models.CurrentUser(r); !user.IsAdmin() {
		query = query.WhereRaw("(visibility <> 'draft' or author_id = ?)", user.ID)
	}
	workouts, err := query.OrderBy("date").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Index", inertia.Props{"week": monday, "workouts": workouts, "types": options.Types})
}

type Form struct {
	Date        date.Date                `json:"date"`
	ClassTypeID *int64                   `json:"class_type_id"`
	Title       string                   `json:"title"`
	Blocks      []models.WorkoutBlock    `json:"blocks"`
	CoachNotes  string                   `json:"coach_notes"`
	Visibility  models.WorkoutVisibility `json:"visibility"`
	ScoreType   *models.ScoreType        `json:"score_type"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.ClassTypeID, rule.Exists("class_types", "id")),
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Blocks, rule.Max(12)),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.WorkoutDraft, models.WorkoutCoaches, models.WorkoutMembers)),
		rule.Field(&f.CoachNotes, rule.Max(5000)),
		rule.Field(&f.ScoreType, rule.In(models.ScoreTypes...)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	w := models.Workout{Date: form.Date, ClassTypeID: form.ClassTypeID, Title: form.Title, Blocks: db.NewJSON(form.Blocks),
		CoachNotes: form.CoachNotes, Visibility: form.Visibility, AuthorID: &models.CurrentUser(r).ID, ScoreType: form.ScoreType}
	return support.Outcome(r, model.Create(r, &w), "Séance ajoutée à la programmation")
}

func Update(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	// A coach doesn't see the drafts of others, so may not change them either...
	if me := models.CurrentUser(r); !me.IsAdmin() && w.Visibility == models.WorkoutDraft && (w.AuthorID == nil || *w.AuthorID != me.ID) {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &w, db.Values{"date": form.Date, "class_type_id": form.ClassTypeID, "title": form.Title,
		"blocks": db.NewJSON(form.Blocks), "coach_notes": form.CoachNotes, "visibility": form.Visibility, "score_type": form.ScoreType}), "Séance mise à jour")
}

func Destroy(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	if me := models.CurrentUser(r); !me.IsAdmin() && (w.AuthorID == nil || *w.AuthorID != me.ID) {
		return support.Refuse(r, "Seuls les gérants peuvent supprimer la séance d'un autre coach")
	}
	return support.Outcome(r, model.Delete(r, &w), "Séance supprimée")
}
