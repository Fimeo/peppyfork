// Package workouttemplates is the programming library: a session saved to start other days from.
package workouttemplates

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

type Form struct {
	Name       string                `json:"name"`
	Category   string                `json:"category"`
	Focus      string                `json:"focus"`
	Blocks     []models.WorkoutBlock `json:"blocks"`
	ScoreType  *models.ScoreType     `json:"score_type"`
	ExerciseID *int64                `json:"exercise_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Required, rule.In(models.WorkoutTemplateCategories...)),
		rule.Field(&f.Focus, rule.Max(120)),
		rule.Field(&f.Blocks, rule.Required, rule.Max(12)),
		rule.Field(&f.ScoreType, rule.In(models.ScoreTypes...)),
		rule.Field(&f.ExerciseID, rule.Exists("exercises", "id")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	t := models.WorkoutTemplate{Name: form.Name, Category: form.Category, Focus: form.Focus, Blocks: db.NewJSON(form.Blocks),
		ScoreType: form.ScoreType, ExerciseID: form.ExerciseID, AuthorID: &models.CurrentUser(r).ID}
	return support.Outcome(r, model.Create(r, &t), "« "+t.Name+" » est dans la bibliothèque")
}

func Destroy(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.WorkoutTemplate](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	if me := models.CurrentUser(r); !me.IsAdmin() && (t.AuthorID == nil || *t.AuthorID != me.ID) {
		return support.Refuse(r, "Seuls les gérants peuvent retirer de la bibliothèque une séance qu'un autre a ajoutée")
	}
	return support.Outcome(r, model.Delete(r, &t), "Séance retirée de la bibliothèque")
}
