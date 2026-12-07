package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

// audienceBox is a box with one member of each kind, and a class some of them come to.
type audienceBox struct {
	client  *laraveltest.Client
	class   models.Class
	members map[string]models.User
}

func subscribed(status models.SubscriptionStatus) func(*factory.Faker, *models.Subscription) {
	return func(_ *factory.Faker, s *models.Subscription) { s.Status = status }
}

func newAudienceBox(t *testing.T) audienceBox {
	t.Helper()
	client, _ := newBox(t)
	box := audienceBox{client: client, class: client.Create(factories.Class), members: map[string]models.User{}}
	add := func(name string, status models.SubscriptionStatus) models.User {
		sub := client.Create(factories.Subscription.State(subscribed(status)))
		member, err := model.Find[models.User](client.Context(), sub.UserID)
		if err != nil {
			t.Fatal(err)
		}
		box.members[name] = member
		return member
	}
	book := func(member models.User, status models.BookingStatus) {
		booking := models.Booking{ClassID: box.class.ID, UserID: &member.ID, Status: status}
		if err := model.Create(client.Context(), &booking); err != nil {
			t.Fatal(err)
		}
	}
	add("active", models.Active)
	add("past_due", models.PastDue)
	add("paused", models.Paused)
	add("former", models.Expired)
	book(add("booked", models.Active), models.Booked)
	book(add("waitlisted", models.Active), models.Waitlisted)
	book(add("cancelled_booking", models.Active), models.Cancelled)
	archived := add("archived_former", models.Expired)
	archive(t, client, archived.ID)
	box.members["prospect"] = client.Create(factories.User)
	return box
}

func (b audienceBox) publish(t *testing.T, audience string, classID int64) models.FeedPost {
	t.Helper()
	form := url.Values{"title": {"Actu " + audience}, "body": {"Texte"}, "published": {"true"},
		"notify_members": {"true"}, "audience": {audience}}
	if classID != 0 {
		form.Set("class_id", fmt.Sprint(classID))
	}
	b.client.Post("/feed", form).AssertFlash("toast", "Publication ajoutée au feed, les adhérents sont prévenus par e-mail")
	post, err := model.Query[models.FeedPost]().Latest("id").First(b.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return post
}

func TestEachFeedAudienceReachesExactlyItsMembers(t *testing.T) {
	for _, tc := range []struct {
		audience string
		class    bool
		want     []string
	}{
		{audience: "active", want: []string{"active", "past_due", "booked", "waitlisted", "cancelled_booking"}},
		{audience: "class", class: true, want: []string{"booked"}},
		{audience: "all", want: []string{"active", "past_due", "paused", "former", "booked", "waitlisted", "cancelled_booking", "prospect"}},
		{audience: "former", want: []string{"former"}},
	} {
		t.Run(tc.audience, func(t *testing.T) {
			box := newAudienceBox(t)
			var classID int64
			if tc.class {
				classID = box.class.ID
			}
			post := box.publish(t, tc.audience, classID)

			for name, member := range box.members {
				reached := slices.Contains(tc.want, name)
				emails, err := model.Query[models.SentEmail]().WhereEq("template_key", "new_feed_post").
					WhereEq("user_id", member.ID).Count(box.client.Context())
				if err != nil {
					t.Fatal(err)
				}
				if want := map[bool]int{true: 1, false: 0}[reached]; emails != want {
					t.Errorf("%s got %d email(s), want %d", name, emails, want)
				}

				as := box.client.ActingAs(&member)
				as.Get("/espace/actus").AssertOK().AssertInertia("MySpace/Feed").
					AssertInertiaMatches(func(props *webtest.JSON) {
						props.Count("posts", map[bool]int{true: 1, false: 0}[reached])
					})
				show := as.Get(fmt.Sprintf("/espace/actus/%d", post.ID))
				if reached {
					show.AssertOK().AssertInertia("MySpace/Post")
				} else {
					show.AssertNotFound()
				}
			}
			if n := sentCount(t, box.client, "new_feed_post"); n != len(tc.want) {
				t.Errorf("%d emails sent, want %d", n, len(tc.want))
			}
		})
	}
}

func TestStaffSeeEveryPostWhateverItsAudience(t *testing.T) {
	box := newAudienceBox(t)
	box.publish(t, "class", box.class.ID)
	box.publish(t, "former", 0)

	box.client.Get("/feed").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("posts", 2).Equals("posts.0.audience", "former").Equals("posts.1.audience", "class").
			Equals("posts.1.class.id", float64(box.class.ID))
	})
}

func TestAMemberDoesNotSeeADraft(t *testing.T) {
	client, _ := newBox(t)
	sub := client.Create(factories.Subscription)
	member, err := model.Find[models.User](client.Context(), sub.UserID)
	if err != nil {
		t.Fatal(err)
	}
	draft := models.FeedPost{Title: "Brouillon", Published: false, Audience: models.AudienceAll}
	if err := model.Create(client.Context(), &draft); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Get("/espace/actus").AssertInertiaMatches(func(props *webtest.JSON) { props.Count("posts", 0) })
	client.ActingAs(&member).Get(fmt.Sprintf("/espace/actus/%d", draft.ID)).AssertNotFound()
}

func TestAClassAudienceNeedsAnExistingClass(t *testing.T) {
	client, _ := newBox(t)
	form := url.Values{"title": {"Info"}, "body": {"Texte"}, "published": {"true"}, "audience": {"class"}}

	client.Post("/feed", form).AssertInvalid("class_id")
	form.Set("class_id", "999999")
	client.Post("/feed", form).AssertInvalid("class_id")
	form.Set("audience", "everyone")
	client.Post("/feed", form).AssertInvalid("audience")

	client.AssertDatabaseCount("feed_posts", 0)
}

func TestOtherAudiencesIgnoreTheClass(t *testing.T) {
	client, _ := newBox(t)
	class := client.Create(factories.Class)

	client.Post("/feed", url.Values{"title": {"Info"}, "body": {"Texte"}, "published": {"true"},
		"audience": {"active"}, "class_id": {fmt.Sprint(class.ID)}})

	client.AssertDatabaseHas("feed_posts", db.Values{"title": "Info", "audience": "active", "class_id": nil})
}
