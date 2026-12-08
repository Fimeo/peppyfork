package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var ClassType = factory.New(func(fake *factory.Faker) models.ClassType {
	return models.ClassType{Name: "CrossFit", Color: "#d8ff3e", DefaultCapacity: 12, DefaultDurationMin: 60, OpenToTrials: true}
})

// Class makes a CrossFit class tomorrow at 18:00 for 12 people.
var Class = factory.New(func(fake *factory.Faker) models.Class {
	start := time.Now().Add(24 * time.Hour).Truncate(time.Hour)
	return models.Class{StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 12}
}).For("class_type", ClassType)

func Capacity(n int64) func(*factory.Faker, *models.Class) {
	return func(_ *factory.Faker, c *models.Class) { c.Capacity = n }
}

// StartingIn moves the class to start d from now, on the hour...
func StartingIn(d time.Duration) func(*factory.Faker, *models.Class) {
	return func(_ *factory.Faker, c *models.Class) {
		c.StartsAt = time.Now().Add(d).Truncate(time.Hour)
		c.EndsAt = c.StartsAt.Add(time.Hour)
	}
}
