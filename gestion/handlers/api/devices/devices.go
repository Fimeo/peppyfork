// Package devices lists the devices signed in to the member's account through the API, and signs
// one of them out, a lost phone for example.
package devices

import (
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Device struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	Current    bool       `json:"current"`
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.APIToken]().WhereEq("user_id", models.CurrentUser(r).ID).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	current := models.HashAPIToken(r.BearerToken())
	list := make([]Device, len(tokens))
	for i, t := range tokens {
		list[i] = Device{ID: t.ID, Name: t.Name, LastUsedAt: t.LastUsedAt, CreatedAt: t.CreatedAt, Current: t.TokenHash == current}
	}
	return web.JSON(map[string]any{"data": list})
}

func Destroy(r *web.Request) *web.Response {
	id, _ := r.PathInt("device")
	deleted, err := model.Query[models.APIToken]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("id", id).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abort(http.StatusNotFound)
	}
	slog.InfoContext(r, "API device signed out.", "user_id", models.CurrentUser(r).ID, "token_id", id)
	return web.NoContent()
}
