// Package myaccount shows members their subscriptions, quota and upcoming classes...
package myaccount

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// Profile is what members see of their own account: what they gave the desk, not the team's notes.
type Profile struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	// PhotoTagsRefused keeps the member's name off the box's photos.
	PhotoTagsRefused bool `json:"photo_tags_refused"`
}

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	subscriptions, err := model.Query[models.Subscription]().With("offer").WhereEq("user_id", me.ID).
		WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue, models.Paused, models.Pending}).
		OrderByRaw("start_date desc").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range subscriptions {
		subscriptions[i].Notes = ""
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
		"me": Profile{FirstName: me.FirstName, LastName: me.LastName, Email: me.Email, Phone: me.Phone, PhotoTagsRefused: me.PhotoTagsRefused}, "subscriptions": subscriptions, "upcoming": upcoming, "membership": membership,
	})
}

// Preferences are what members choose themselves in their account.
type Preferences struct {
	PhotoTagsRefused bool `json:"photo_tags_refused"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Preferences]()
	if err != nil {
		return web.Fail(err)
	}
	message := "On pourra de nouveau t'identifier sur les photos"
	if form.PhotoTagsRefused {
		message = "Personne ne pourra plus t'identifier sur les photos"
	}
	return support.Outcome(r, actions.RefusePhotoTags(r, models.CurrentUser(r).ID, form.PhotoTagsRefused), message)
}
