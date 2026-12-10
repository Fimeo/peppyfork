// Package memberexports gives the managers everything the box keeps about a member in one file,
// to answer a request for their data.
package memberexports

import (
	"encoding/json"
	"fmt"
	"io"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	subscriptions, err := model.Query[models.Subscription]().With("offer").WhereEq("user_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	bookings, err := model.Query[models.Booking]().With("class.class_type").WhereEq("user_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := model.Query[models.Payment]().WhereEq("user_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	performances, err := model.Query[models.Performance]().WhereEq("user_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	notes, err := model.Query[models.MemberNote]().WhereEq("member_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	emails, err := model.Query[models.SentEmail]().WhereEq("user_id", member.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	data := map[string]any{
		"member": member, "subscriptions": subscriptions, "bookings": bookings, "payments": payments,
		"performances": performances, "notes": notes, "emails": emails,
	}
	name := fmt.Sprintf("donnees-adherent-%d.json", member.ID)
	return web.StreamDownload(name, func(w io.Writer) error {
		out := json.NewEncoder(w)
		out.SetIndent("", "  ")
		return out.Encode(data)
	})
}
