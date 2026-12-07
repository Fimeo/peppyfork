package history

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Type    string `json:"type"`
	ActorID int64  `json:"acteur"`
	Action  string `json:"action"`
	Q       string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.AuditLog]().With("actor")
	if filters.Type != "" {
		q = q.WhereEq("entity_type", filters.Type)
	}
	if filters.ActorID != 0 {
		q = q.WhereEq("actor_id", filters.ActorID)
	}
	if filters.Action != "" {
		q = q.WhereEq("action", filters.Action)
	}
	if filters.Q != "" {
		q = q.WhereRaw("summary ilike ?", "%"+filters.Q+"%")
	}
	logs, err := q.Latest("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	types, err := db.Select[string](r, "select distinct entity_type from audit_logs order by 1")
	if err != nil {
		return web.Fail(err)
	}
	actors, err := model.Query[models.User]().WhereRaw("id in (select distinct actor_id from audit_logs)").OrderBy("first_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("History/Index", inertia.Props{"logs": logs, "filters": filters, "types": types, "actors": actors})
}
