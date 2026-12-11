// Package performances is the member's training log through the API: their results with their
// records, logged, changed and removed by themselves.
package performances

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	ExerciseID int64 `json:"exercise_id"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	history, err := actions.PerformanceHistory(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	list := []api.Performance{}
	for _, p := range history {
		if filters.ExerciseID != 0 && (p.ExerciseID == nil || *p.ExerciseID != filters.ExerciseID) {
			continue
		}
		list = append(list, api.PerformanceOf(p))
	}
	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[support.PerformanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	p := form.Performance()
	record, err := actions.LogExercise(r, models.CurrentUser(r).ID, *models.CurrentUser(r), form.ExerciseID, &p)
	if err != nil {
		return web.Fail(err)
	}
	message := "Performance enregistrée"
	if record {
		message = "Nouveau record personnel sur " + p.Exercise.Name + " !"
	}
	return web.Created(map[string]any{"performance": api.PerformanceOf(p), "record": record, "message": message})
}

func Update(r *web.Request) *web.Response {
	p, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[support.PerformanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdatePerformance(r, &p, form.Performance()); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"performance": api.PerformanceOf(p)})
}

func Destroy(r *web.Request) *web.Response {
	p, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &p); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// own finds a result of the signed-in member, and nobody else's.
func own(r *web.Request) (models.Performance, error) {
	id, _ := r.PathInt("performance")
	return actions.OwnPerformance(r, int64(id), models.CurrentUser(r).ID)
}
