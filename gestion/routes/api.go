package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/features"
	"app/handlers/api/bookings"
	"app/handlers/api/box"
	"app/handlers/api/checkins"
	"app/handlers/api/classes"
	"app/handlers/api/devices"
	"app/handlers/api/exercises"
	"app/handlers/api/invoices"
	"app/handlers/api/logincodes"
	"app/handlers/api/openapi"
	"app/handlers/api/performances"
	"app/handlers/api/posts"
	"app/handlers/api/profile"
	"app/handlers/api/scores"
	"app/handlers/api/subscriptions"
	"app/handlers/api/tokens"
	"app/handlers/api/workouts"
)

// API is the members' REST API, under /api/v1, described in API.md.
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(features.Require(features.MemberAPI)).Group(memberAPI)
}

func memberAPI(route *routing.Router) {
	route.Post("/tokens", tokens.Store)
	route.Middleware(features.Require(features.LoginCodes)).Post("/login-codes", logincodes.Store)
	route.Get("/box", box.Show)
	route.Get("/openapi.json", openapi.Show)

	route.Middleware(auth.Via(tokens.User)).Group(func(route *routing.Router) {
		route.Delete("/tokens/current", tokens.Destroy)
		route.Get("/devices", devices.Index)
		route.Delete("/devices/{device}", devices.Destroy)
		route.Get("/me", profile.Show)
		route.Get("/classes", classes.Index)
		route.Get("/classes/{class}", classes.Show)
		route.Post("/classes/{class}/bookings", bookings.Store)
		route.Get("/bookings", bookings.Index)
		route.Delete("/bookings/{booking}", bookings.Destroy)
		route.Get("/subscriptions", subscriptions.Index)

		route.Middleware(features.Require(features.Programming)).Group(func(route *routing.Router) {
			route.Get("/workouts", workouts.Index)
			route.Get("/workouts/{workout}", workouts.Show)
		})
		route.Middleware(features.Require(features.Performances)).Group(func(route *routing.Router) {
			route.Post("/workouts/{workout}/scores", scores.Store)
			route.Get("/exercises", exercises.Index)
			route.Get("/performances", performances.Index)
			route.Post("/performances", performances.Store)
			route.Put("/performances/{performance}", performances.Update)
			route.Delete("/performances/{performance}", performances.Destroy)
		})
		route.Middleware(features.Require(features.Checkin)).Post("/checkins", checkins.Store)
		route.Middleware(features.Require(features.Invoices)).Group(func(route *routing.Router) {
			route.Get("/invoices", invoices.Index)
			route.Get("/invoices/{invoice}/pdf", invoices.Show)
		})
		route.Middleware(features.Require(features.Feed)).Get("/posts", posts.Index)
	})
}
