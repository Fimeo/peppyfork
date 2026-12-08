// Package taskcompletions ticks a task off, or puts it back on the list. Anyone on the team may,
// as the one who did it is often not the one it was given to...
package taskcompletions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &task, db.Values{"status": models.TaskDone, "done_at": date.Now(r), "done_by_id": models.CurrentUser(r).ID})
	return support.Outcome(r, err, "Tâche faite")
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &task, db.Values{"status": models.TaskTodo, "done_at": nil, "done_by_id": nil})
	return support.Outcome(r, err, "Tâche remise à faire")
}
