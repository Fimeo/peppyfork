// Package classworkouts gives one class its own session, apart from the one of its class type.
// It is then changed or removed like any session; once removed, the class follows its type again.
package classworkouts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	class, err := model.FromRoute[models.Class](r, "class")
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.OwnWorkout(r, class, models.CurrentUser(r))
	return support.Outcome(r, err, "Ce cours a maintenant sa propre séance")
}
