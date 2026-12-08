package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Prospect makes a new prospect who came through the trial form.
var Prospect = factory.New(func(fake *factory.Faker) models.Prospect {
	return models.Prospect{
		FirstName: fake.FirstName(),
		LastName:  fake.LastName(),
		Email:     fake.Unique().Email(),
		Phone:     "06 98 76 54 32",
		Level:     "beginner",
		Source:    models.SourceForm,
		Status:    models.ProspectNew,
	}
})
