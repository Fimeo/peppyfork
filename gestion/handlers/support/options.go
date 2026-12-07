package support

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Options are the lists the planning forms choose from.
type Options struct {
	Types   []models.ClassType
	Coaches []models.User
}

func PlanningOptions(ctx context.Context) (Options, error) {
	types, err := model.Query[models.ClassType]().WhereEq("archived", false).OrderBy("name").Get(ctx)
	if err != nil {
		return Options{}, err
	}
	staff, err := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("first_name").Get(ctx)
	coaches := make([]models.User, len(staff))
	for i := range staff {
		coaches[i] = *staff[i].Card()
	}
	return Options{Types: types, Coaches: coaches}, err
}
