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

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	Week string `json:"semaine"`
}

// Index is the week at a glance: each day's classes, and the session of each class type or class.
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	monday := support.WeekStart(r, filters.Week)
	workouts, err := model.Query[models.Workout]().With("class_type", "author").Scope(models.WorkoutsVisibleTo(models.CurrentUser(r))).
		WhereGe("date", monday).WhereLt("date", monday.AddDays(7)).OrderBy("date").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range workouts {
		workouts[i].Author = workouts[i].Author.Card()
	}
	loc := support.Location(r)
	classes, err := model.Query[models.Class]().With("class_type").WhereNull("cancelled_at").
		WhereGe("starts_at", monday.In(loc)).WhereLt("starts_at", monday.AddDays(7).In(loc)).OrderBy("starts_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Programming/Index", inertia.Props{"week": monday, "workouts": workouts, "classes": classes, "types": options.Types})
}

// Form is a session for a day and class type (or every class when there is none), or for one
// class, whose day and type then come from the class.
type Form struct {
	Date        date.Date                `json:"date"`
	ClassTypeID *int64                   `json:"class_type_id"`
	ClassID     *int64                   `json:"class_id"`
	Title       string                   `json:"title"`
	Focus       string                   `json:"focus"`
	Blocks      []models.WorkoutBlock    `json:"blocks"`
	CoachNotes  string                   `json:"coach_notes"`
	Visibility  models.WorkoutVisibility `json:"visibility"`
	ScoreType   *models.ScoreType        `json:"score_type"`
	ExerciseID  *int64                   `json:"exercise_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Required),
		rule.Field(&f.ClassTypeID, rule.Exists("class_types", "id")),
		rule.Field(&f.ClassID, rule.Exists("classes", "id")),
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Focus, rule.Max(120)),
		rule.Field(&f.Blocks, rule.Max(12)),
		rule.Field(&f.Visibility, rule.Required, rule.In(models.WorkoutDraft, models.WorkoutCoaches, models.WorkoutMembers)),
		rule.Field(&f.CoachNotes, rule.Max(5000)),
		rule.Field(&f.ScoreType, rule.In(models.ScoreTypes...)),
		rule.Field(&f.ExerciseID, rule.Exists("exercises", "id")),
	)
}

func (f *Form) workout() models.Workout {
	blocks := f.Blocks
	if blocks == nil {
		blocks = []models.WorkoutBlock{}
	}
	return models.Workout{Date: f.Date, ClassTypeID: f.ClassTypeID, ClassID: f.ClassID, Title: f.Title, Focus: f.Focus, Blocks: db.NewJSON(blocks),
		CoachNotes: f.CoachNotes, Visibility: f.Visibility, ScoreType: f.ScoreType, ExerciseID: f.ExerciseID}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	w := form.workout()
	w.AuthorID = &models.CurrentUser(r).ID
	return support.Outcome(r, actions.CreateWorkout(r, &w), "Séance ajoutée à la programmation")
}

func Update(r *web.Request) *web.Response {
	w, err := model.FromRoute[models.Workout](r, "workout")
	if err != nil {
		return web.Fail(err)
	}
	// A coach doesn't see the drafts of others, so may not change them either...
	if !w.VisibleTo(models.CurrentUser(r)) {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.UpdateWorkout(r, &w, form.workout()), "Séance enregistrée")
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
