// Package exercises is the box's catalogue of lifts, skills and benchmarks that members log
// their performances on. The whole team adds to it; managers correct and retire entries.
package exercises

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	exercises, err := model.Query[models.Exercise]().WithCount("performances").OrderBy("archived").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Exercises/Index", inertia.Props{"exercises": exercises})
}

type Form struct {
	Name        string           `json:"name"`
	Category    string           `json:"category"`
	ScoreType   models.ScoreType `json:"score_type"`
	Description string           `json:"description"`
	Archived    bool             `json:"archived"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := rule.Unique("exercises", "name")
	if id, err := r.PathInt("exercise"); err == nil {
		unique = unique.Ignore(id)
	}
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80), rule.Message(unique, "Ce mouvement existe déjà dans le catalogue.")),
		rule.Field(&f.Category, rule.Required, rule.In(models.ExerciseCategories...)),
		rule.Field(&f.ScoreType, rule.Required, rule.In(models.ScoreTypes...)),
		rule.Field(&f.Description, rule.Max(500)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	e := models.Exercise{Name: form.Name, Category: form.Category, ScoreType: form.ScoreType, Description: form.Description,
		AuthorID: &models.CurrentUser(r).ID}
	return support.Outcome(r, model.Create(r, &e), "Mouvement ajouté au catalogue")
}

func Update(r *web.Request) *web.Response {
	e, err := model.FromRoute[models.Exercise](r, "exercise")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ScoreType != e.ScoreType {
		used, err := model.Query[models.Performance]().WhereEq("exercise_id", e.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if used {
			return support.Refuse(r, "Des performances sont déjà notées sur ce mouvement : son type de score ne peut plus changer")
		}
	}
	return support.Outcome(r, model.Update(r, &e, db.Values{"name": form.Name, "category": form.Category, "score_type": form.ScoreType,
		"description": form.Description, "archived": form.Archived}), "Mouvement mis à jour")
}

func Destroy(r *web.Request) *web.Response {
	e, err := model.FromRoute[models.Exercise](r, "exercise")
	if err != nil {
		return web.Fail(err)
	}
	used, err := model.Query[models.Performance]().WhereEq("exercise_id", e.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if used {
		return support.Refuse(r, "Des performances sont notées sur ce mouvement : archive-le plutôt que de le supprimer")
	}
	return support.Outcome(r, model.Delete(r, &e), "Mouvement supprimé")
}
