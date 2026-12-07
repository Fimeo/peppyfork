package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes an active member whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		FirstName:       fake.FirstName(),
		LastName:        fake.LastName(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.Member,
		Status:          "active",
		Phone:           "06 12 34 56 78",
	}
})

var Manager = User.State(func(_ *factory.Faker, u *models.User) { u.Role = models.Owner })

var Admin = User.State(func(_ *factory.Faker, u *models.User) { u.Role = models.Admin })

var Coach = User.State(func(_ *factory.Faker, u *models.User) {
	u.Role = models.Coach
	u.HourlyRateCents = 2500
})
