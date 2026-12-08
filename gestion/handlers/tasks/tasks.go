// Package tasks is the team's to-do list: what each one has to do, what is late, what is done...
package tasks

import (
	"slices"

	"go.laravel.com/auth"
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
	View string `json:"vue"`
}

const listLimit = 200

func Index(r *web.Request) *web.Response {
	filters := Filters{View: "mine"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	today := date.TodayIn(r, support.Location(r))
	view := func(name string) *model.Builder[models.Task] {
		q := model.Query[models.Task]()
		switch name {
		case "all":
			return q.WhereEq("status", models.TaskTodo)
		case "overdue":
			return q.WhereEq("status", models.TaskTodo).WhereLt("due_on", today)
		case "done":
			return q.WhereEq("status", models.TaskDone)
		}
		return q.Scope(models.OpenTasksOf(me))
	}
	if !slices.Contains([]string{"mine", "all", "overdue", "done"}, filters.View) {
		filters.View = "mine"
	}
	counts := map[string]int{}
	for _, name := range []string{"mine", "all", "overdue"} {
		n, err := view(name).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[name] = n
	}
	query := view(filters.View)
	query = query.With("assignee", "member", "created_by", "done_by").Limit(listLimit)
	if filters.View == "done" {
		query = query.OrderByDesc("done_at")
	} else {
		query = query.OrderByRaw("due_on asc nulls last, id")
	}
	tasks, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range tasks {
		t := &tasks[i]
		t.Assignee, t.CreatedBy, t.DoneBy, t.Member = t.Assignee.Card(), t.CreatedBy.Card(), t.DoneBy.Card(), t.Member.Card()
	}
	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks": tasks, "filters": filters, "counts": counts, "staff": options.Coaches, "today": today,
	})
}

type Form struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueOn       *date.Date `json:"due_on"`
	AssigneeID  *int64     `json:"assignee_id"`
	MemberID    *int64     `json:"member_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.AssigneeID, model.Exists[models.User]().WhereGroup(models.ActiveStaff).Message("Choisis un membre de l'équipe.")),
		rule.Field(&f.MemberID, model.Exists[models.User]().WhereGroup(models.Members).Message("Choisis un adhérent.")),
	)
}

func (f Form) values() db.Values {
	return db.Values{"title": f.Title, "description": f.Description, "due_on": f.DueOn, "assignee_id": f.AssigneeID, "member_id": f.MemberID}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	task := models.Task{Title: form.Title, Description: form.Description, DueOn: form.DueOn, AssigneeID: form.AssigneeID,
		MemberID: form.MemberID, Status: models.TaskTodo, CreatedByID: &models.CurrentUser(r).ID}
	return support.Outcome(r, model.Create(r, &task), "Tâche ajoutée")
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditTask(task)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &task, form.values()), "Tâche modifiée")
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditTask(task)); err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &task), "Tâche supprimée")
}
