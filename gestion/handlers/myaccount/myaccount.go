// Package myaccount shows members their subscriptions, quota and upcoming classes...
package myaccount

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	subscriptions, err := model.Query[models.Subscription]().With("offer").WhereEq("user_id", me.ID).
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue, models.Paused, models.Pending}).
		OrderByRaw("start_date desc").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	upcoming, err := model.Query[models.Booking]().With("class.class_type").WhereEq("user_id", me.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).
		WhereRaw("class_id in (select id from classes where starts_at > ?)", date.Now(r)).
		OrderByRaw("(select starts_at from classes where classes.id = bookings.class_id)").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	membership, err := actions.MembershipAt(r, me.ID, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Account", inertia.Props{
		"me": me, "subscriptions": subscriptions, "upcoming": upcoming, "membership": membership,
	})
}
