// Package exercises is the box's catalogue of movements, as members log their results on it.
package exercises

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	found, err := model.Query[models.Exercise]().WhereEq("archived", false).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]api.Exercise, len(found))
	for i, e := range found {
		list[i] = api.ExerciseOf(e)
	}
	return web.JSON(map[string]any{"data": list})
}
