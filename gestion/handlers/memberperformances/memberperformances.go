// Package memberperformances lets the team note a member's result, on a test day for instance,
// and take back one they noted.
package memberperformances

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[support.PerformanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	return support.LogPerformance(r, member.ID, form)
}

func Destroy(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Performance](r, "performance")
	if err != nil {
		return web.Fail(err)
	}
	if me := models.CurrentUser(r); !me.IsAdmin() && (p.EnteredByID == nil || *p.EnteredByID != me.ID) {
		return support.Refuse(r, "Seuls les gérants peuvent supprimer une performance notée par quelqu'un d'autre")
	}
	return support.Outcome(r, model.Delete(r, &p), "Performance supprimée")
}
