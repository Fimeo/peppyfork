package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Offer = factory.New(func(fake *factory.Faker) models.Offer {
	return models.Offer{Name: "Illimité", Kind: models.Membership, PriceCents: 8900, Active: true, ShowWorkout: true, ShowAttendees: true}
})

func Weekly(n int64) func(*factory.Faker, *models.Offer) {
	return func(_ *factory.Faker, o *models.Offer) {
		o.Name = "Formule"
		o.MaxSessions = &n
	}
}

var PackOffer = Offer.State(func(_ *factory.Faker, o *models.Offer) {
	o.Name, o.Kind, o.PriceCents = "Carte 10 séances", models.Pack, 18000
	o.SessionsCount, o.ValidityDays = new(int64(10)), new(int64(180))
})

// Subscription makes an active subscription that started a month ago.
var Subscription = factory.New(func(fake *factory.Faker) models.Subscription {
	return models.Subscription{
		Status:        models.Active,
		StartDate:     date.Of(fake.Now()).AddDays(-30),
		PriceCents:    8900,
		PaymentMethod: "sepa",
	}
}).For("user", User).For("offer", Offer)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{Name: "Shaker", Category: "Accessoires", PriceCents: 1200, Stock: 10, LowStockThreshold: 3, Active: true, TrackStock: true}
})

// Rules sets an offer's booking rules: a quota per week or month and bookings ahead...
func Rules(max int64, period string, ahead int64) func(*factory.Faker, *models.Offer) {
	return func(_ *factory.Faker, o *models.Offer) {
		o.MaxSessions, o.QuotaPeriod = &max, period
		if ahead > 0 {
			o.MaxFutureBookings = &ahead
		}
	}
}
