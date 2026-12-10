package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func newPhotoBox(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()
	return newBox(t, laraveltest.FakeDisk("public"))
}

func photoFile(name string) webtest.File {
	return webtest.FakeImage("files", name, 40, 30)
}

// fakeFile starts with the bytes that make a file of its kind, and weighs size bytes.
func fakeFile(name string, head []byte, size int) webtest.File {
	return webtest.File{Field: "files", Name: name, Content: append(head, make([]byte, size-len(head))...)}
}

var (
	pngHead  = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	heicHead = []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic")
	mp4Head  = []byte("\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isomiso2")
)

// pastClass is a class that ended an hour ago, with these members booked.
func pastClass(t *testing.T, client *laraveltest.Client, members ...models.User) models.Class {
	t.Helper()
	class := client.Create(factories.Class.State(factories.StartingIn(-2 * time.Hour)))
	for _, m := range members {
		booking := models.Booking{ClassID: class.ID, UserID: &m.ID, Status: models.Booked}
		if err := model.Create(client.Context(), &booking); err != nil {
			t.Fatal(err)
		}
	}
	return class
}

// addMedia saves a photo directly, without a file, for the visibility rules.
func addMedia(t *testing.T, client *laraveltest.Client, m models.Media) models.Media {
	t.Helper()
	m.Kind, m.Mime, m.Size = models.Photo, "image/jpeg", 1000
	if m.Path == "" {
		m.Path = fmt.Sprintf("media/test-%d.jpg", time.Now().UnixNano())
	}
	if m.Visibility == "" {
		m.Visibility = models.MediaMembers
	}
	if m.Date.IsZero() {
		m.Date = dateOf(time.Now())
	}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func classPhoto(t *testing.T, client *laraveltest.Client, class models.Class, by models.User) models.Media {
	t.Helper()
	return addMedia(t, client, models.Media{ClassID: &class.ID, ClassTypeID: &class.ClassTypeID, Date: dateOf(class.StartsAt), UploadedByID: &by.ID})
}

func mediaIDs(t *testing.T, res *webtest.Response, path string) []int64 {
	t.Helper()
	var ids []int64
	for _, m := range res.AssertOK().Prop[[]map[string]any](path) {
		ids = append(ids, int64(m["id"].(float64)))
	}
	return ids
}

func sameIDs(t *testing.T, what string, got []int64, want ...models.Media) {
	t.Helper()
	var ids []int64
	for _, m := range want {
		ids = append(ids, m.ID)
	}
	slices.Sort(got)
	slices.Sort(ids)
	if !slices.Equal(got, ids) {
		t.Errorf("%s shows %v, want %v", what, got, ids)
	}
}

func TestTheTeamAddsPhotosToAClass(t *testing.T) {
	client, manager := newPhotoBox(t)
	class := pastClass(t, client)

	client.Upload("/medias", url.Values{"class_id": {fmt.Sprint(class.ID)}, "caption": {"Le WOD"}},
		photoFile("a.png"), photoFile("b.png")).AssertFlash("toast", "Photos ajoutées")

	media, err := model.Query[models.Media]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(media) != 2 || media[0].Position != 0 || media[1].Position != 1 || media[0].Caption != "Le WOD" {
		t.Fatalf("media are %+v", media)
	}
	m := media[0]
	if m.Width == nil || *m.Width != 40 || *m.Height != 30 || m.Date != dateOf(class.StartsAt) || *m.ClassTypeID != class.ClassTypeID {
		t.Errorf("photo is %+v", m)
	}
	client.Disk("public").AssertExists(m.Path).AssertExists(m.ThumbPath)
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "media", "action": "created", "actor_id": manager.ID})
	sameIDs(t, "the class page", mediaIDs(t, client.Get(fmt.Sprintf("/cours/%d", class.ID)), "media"), media...)
}

func TestOnlyPhotosOfAReasonableSizeAreAccepted(t *testing.T) {
	client, _ := newPhotoBox(t)
	class := pastClass(t, client)
	fields := url.Values{"class_id": {fmt.Sprint(class.ID)}}

	client.Upload("/medias", fields, webtest.FakeFile("files", "notes.txt", 10)).AssertInvalid("files.0")
	client.Upload("/medias", fields, fakeFile("clip.mp4", mp4Head, 4096)).
		AssertInvalidMessage("files.0", "Seules les photos JPG, PNG ou WebP sont acceptées.")
	client.Upload("/medias", fields, fakeFile("photo.heic", heicHead, 4096)).
		AssertInvalidMessage("files.0", "Les photos HEIC ne sont pas acceptées : envoie-la en JPG, PNG ou WebP.")
	client.Upload("/medias", fields, fakeFile("big.png", pngHead, 9<<20)).
		AssertInvalidMessage("files.0", "Une photo ne doit pas dépasser 8 Mo.")
	client.Upload("/medias", url.Values{}, photoFile("a.png")).AssertInvalid("class_id")
	client.AssertDatabaseCount("media", 0)
}

func TestMembersCannotAddPhotosThroughTheBackOffice(t *testing.T) {
	client, _ := newPhotoBox(t)
	member := client.Create(factories.User)
	class := pastClass(t, client, member)
	w := models.Workout{Date: dateOf(time.Now()), Title: "Fran", Visibility: models.WorkoutMembers}
	if err := model.Create(client.Context(), &w); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).Upload("/medias", url.Values{"class_id": {fmt.Sprint(class.ID)}}, photoFile("a.png")).AssertForbidden()
	client.ActingAs(&member).Upload("/medias", url.Values{"workout_id": {fmt.Sprint(w.ID)}}, photoFile("a.png")).AssertForbidden()
	client.AssertDatabaseCount("media", 0)
}

func TestACoachDeletesTheirOwnPhotosAndTheMembersButNotTheOthers(t *testing.T) {
	client, manager := newPhotoBox(t)
	coach := client.Create(factories.Coach)
	member := client.Create(factories.User)
	class := pastClass(t, client, member)
	byManager := classPhoto(t, client, class, manager)
	byMember := classPhoto(t, client, class, member)

	client = client.ActingAs(&coach)
	client.Upload("/medias", url.Values{"class_id": {fmt.Sprint(class.ID)}}, photoFile("a.png"))
	own, err := model.Query[models.Media]().WhereEq("uploaded_by_id", coach.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("public").AssertExists(own.Path)

	client.Delete(fmt.Sprintf("/medias/%d", byManager.ID)).AssertFlash("error", "Un coach ne supprime que ses photos et celles des adhérents")
	client.AssertModelExists(&byManager)
	client.Delete(fmt.Sprintf("/medias/%d", byMember.ID)).AssertFlash("toast", "Photo supprimée")
	client.Delete(fmt.Sprintf("/medias/%d", own.ID)).AssertFlash("toast", "Photo supprimée")
	client.AssertModelMissing(&byMember)
	client.AssertModelMissing(&own)
	client.Disk("public").AssertMissing(own.Path).AssertMissing(own.ThumbPath)
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "media", "action": "deleted", "actor_id": coach.ID})

	client.ActingAs(&manager).Delete(fmt.Sprintf("/medias/%d", byManager.ID)).AssertFlash("toast", "Photo supprimée")
}

func TestMembersAddPhotosOnlyToAClassTheyCameTo(t *testing.T) {
	client, _ := newPhotoBox(t)
	member := client.Create(factories.User)
	absent := client.Create(factories.User)
	class := pastClass(t, client, member, absent)
	other := pastClass(t, client)
	upcoming := client.Create(factories.Class.State(factories.StartingIn(48 * time.Hour)))
	booking := models.Booking{ClassID: upcoming.ID, UserID: &member.ID, Status: models.Booked}
	if err := model.Create(client.Context(), &booking); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("bookings").WhereEq("class_id", class.ID).WhereEq("user_id", absent.ID).
		Update(client.Context(), db.Values{"attendance": "absent"}); err != nil {
		t.Fatal(err)
	}
	upload := func(who models.User, c models.Class, files ...webtest.File) *webtest.Response {
		return client.ActingAs(&who).Upload(fmt.Sprintf("/espace/cours/%d/photos", c.ID), nil, files...)
	}

	upload(member, other, photoFile("a.png")).AssertFlash("error", "Tu peux ajouter des photos seulement aux cours auxquels tu as participé")
	upload(absent, class, photoFile("a.png")).AssertFlash("error", "Tu peux ajouter des photos seulement aux cours auxquels tu as participé")
	upload(member, upcoming, photoFile("a.png")).AssertFlash("error", "Tu pourras ajouter des photos une fois le cours commencé")
	upload(member, class, fakeFile("clip.mp4", mp4Head, 4096)).AssertInvalid("files.0")
	client.AssertDatabaseCount("media", 0)

	upload(member, class, photoFile("a.png")).AssertFlash("toast", "Merci pour les photos !")
	client.AssertDatabaseHas("media", db.Values{"class_id": class.ID, "uploaded_by_id": member.ID, "visibility": "members"})
	client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "media", "action": "created", "actor_id": member.ID})

	many := make([]webtest.File, actions.MaxMemberPhotos)
	for i := range many {
		many[i] = photoFile(fmt.Sprintf("%d.png", i))
	}
	upload(member, class, many...).AssertFlash("error", "10 photos maximum par cours : tu en as déjà ajouté 1")
	client.AssertDatabaseCount("media", 1)
}

func TestMembersDeleteOnlyTheirOwnPhotos(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	friend := client.Create(factories.User)
	class := pastClass(t, client, member, friend)
	client.ActingAs(&member).Upload(fmt.Sprintf("/espace/cours/%d/photos", class.ID), nil, photoFile("a.png"))
	mine, err := model.Query[models.Media]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	byTeam := classPhoto(t, client, class, manager)

	client.ActingAs(&friend).Delete(fmt.Sprintf("/espace/photos/%d", mine.ID)).AssertNotFound()
	client.ActingAs(&member).Delete(fmt.Sprintf("/espace/photos/%d", byTeam.ID)).AssertNotFound()
	client.ActingAs(&member).Delete(fmt.Sprintf("/medias/%d", byTeam.ID)).AssertForbidden()
	client.AssertModelExists(&mine)

	res := client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID))
	for _, m := range res.Prop[[]map[string]any]("photos.class") {
		if mine := m["id"].(float64) == float64(mine.ID); m["can_delete"] != mine || m["uploaded_by"] != nil {
			t.Errorf("a member sees %v", m)
		}
	}
	client.ActingAs(&member).Delete(fmt.Sprintf("/espace/photos/%d", mine.ID)).AssertFlash("toast", "Photo supprimée")
	client.AssertModelMissing(&mine)
	client.Disk("public").AssertMissing(mine.Path)
}

func TestMembersSeeOnlyThePhotosShownToThem(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	class := pastClass(t, client, member)
	cancelled := pastClass(t, client)
	now := time.Now()
	if _, err := db.Table("classes").WhereEq("id", cancelled.ID).Update(client.Context(), db.Values{"cancelled_at": now}); err != nil {
		t.Fatal(err)
	}
	today := dateOf(now)
	published := models.Workout{Date: today, Title: "Fran", Visibility: models.WorkoutMembers, ClassTypeID: &class.ClassTypeID}
	draft := models.Workout{Date: today, Title: "Secret", Visibility: models.WorkoutDraft, AuthorID: &manager.ID}
	for _, w := range []*models.Workout{&published, &draft} {
		if err := model.Create(client.Context(), w); err != nil {
			t.Fatal(err)
		}
	}
	shown := classPhoto(t, client, class, manager)
	staffOnly := addMedia(t, client, models.Media{ClassID: &class.ID, Date: dateOf(class.StartsAt), Visibility: models.MediaStaff})
	ofCancelled := classPhoto(t, client, cancelled, manager)
	demo := addMedia(t, client, models.Media{WorkoutID: &published.ID, Date: today, ClassTypeID: &class.ClassTypeID})
	ofDraft := addMedia(t, client, models.Media{WorkoutID: &draft.ID, Date: today})

	sameIDs(t, "the member gallery", mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie"), "media.data"), shown, demo)
	res := client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", class.ID))
	sameIDs(t, "the member class page", mediaIDs(t, res, "photos.class"), shown)
	sameIDs(t, "the member class page's WOD", mediaIDs(t, res, "photos.workout"), demo)
	client.ActingAs(&member).Get(fmt.Sprintf("/espace/cours/%d", cancelled.ID)).AssertProp("photos.class", []any{})

	sameIDs(t, "the team gallery", mediaIDs(t, client.ActingAs(&manager).Get("/galerie"), "media.data"), shown, staffOnly, ofCancelled, demo, ofDraft)
	coach := client.Create(factories.Coach)
	sameIDs(t, "a coach's gallery", mediaIDs(t, client.ActingAs(&coach).Get("/galerie"), "media.data"), shown, staffOnly, ofCancelled, demo)

	// The WOD of the day shows its own photos and those of the day's classes of its type...
	score := models.ScoreTime
	if _, err := db.Table("workouts").WhereEq("id", published.ID).Update(client.Context(), db.Values{"score_type": score}); err != nil {
		t.Fatal(err)
	}
	wod := client.ActingAs(&member).Get(fmt.Sprintf("/espace/wods/%d", published.ID))
	sameIDs(t, "the WOD page", mediaIDs(t, wod, "photos.workout"), demo)
	sameIDs(t, "the WOD page's day", mediaIDs(t, wod, "photos.day"), shown)

	// Once the WOD goes back to draft, its photos go with it...
	if _, err := db.Table("workouts").WhereEq("id", published.ID).Update(client.Context(), db.Values{"visibility": models.WorkoutDraft}); err != nil {
		t.Fatal(err)
	}
	sameIDs(t, "the member gallery", mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie"), "media.data"), shown)
}

func TestTheGalleriesFilterByDayAndClassType(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	crossfit := pastClass(t, client, member)
	yoga := client.Create(factories.Class.State(factories.StartingIn(-26 * time.Hour)))
	lastWeek := client.Create(factories.Class.State(factories.StartingIn(-7 * 24 * time.Hour)))
	a := classPhoto(t, client, crossfit, manager)
	b := classPhoto(t, client, yoga, manager)
	c := classPhoto(t, client, lastWeek, manager)

	day := dateOf(crossfit.StartsAt).Format("2006-01-02")
	sameIDs(t, "the day", mediaIDs(t, client.Get("/galerie?jour="+day), "media.data"), a)
	sameIDs(t, "the class type", mediaIDs(t, client.Get(fmt.Sprintf("/galerie?type=%d", yoga.ClassTypeID)), "media.data"), b)
	sameIDs(t, "everything", mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie"), "media.data"), a, b, c)
	sameIDs(t, "the member's day and type", mediaIDs(t, client.ActingAs(&member).Get(fmt.Sprintf("/espace/galerie?jour=%s&type=%d", day, crossfit.ClassTypeID)), "media.data"), a)

	newest := mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie"), "media.data")
	if newest[2] != c.ID {
		t.Errorf("the gallery shows %v, want last week's photo last", newest)
	}
}

func TestTheTeamTagsMembersWhoMayUntagThemselves(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	other := client.Create(factories.User)
	class := pastClass(t, client, member, other)
	photo := classPhoto(t, client, class, manager)
	untagged := classPhoto(t, client, class, manager)

	client.PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID}).AssertFlash("toast", "Personne identifiée")
	client.PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": other.ID})
	client.PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID})
	client.AssertDatabaseCount("media_tags", 2)
	// Telling the member is off until the box turns it on...
	client.AssertDatabaseMissing("sent_emails", db.Values{"template_key": "media_tagged"})

	sameIDs(t, "my photos", mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie?mes=1"), "media.data"), photo)
	sameIDs(t, "all photos", mediaIDs(t, client.ActingAs(&member).Get("/espace/galerie"), "media.data"), photo, untagged)
	names := map[string]bool{}
	for _, tag := range client.ActingAs(&member).Get("/espace/galerie?mes=1").Prop[[]map[string]any]("media.data.0.tags") {
		names[tag["name"].(string)] = true
	}
	if !names[member.ShortName()] || !names[other.ShortName()] {
		t.Errorf("tags show %v, want short names", names)
	}

	mine, err := model.Query[models.MediaTag]().WhereEq("user_id", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := model.Query[models.MediaTag]().WhereEq("user_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&member).Delete(fmt.Sprintf("/espace/identifications/%d", theirs.ID)).AssertNotFound()
	client.ActingAs(&member).Delete(fmt.Sprintf("/espace/identifications/%d", mine.ID)).AssertFlash("toast", "Tu n'es plus identifié(e) sur cette photo")
	client.AssertModelMissing(&mine)
	client.ActingAs(&member).Get("/espace/galerie?mes=1").AssertProp("media.data", []any{})
}

func TestTaggedMembersAreToldWhenTheBoxWantsIt(t *testing.T) {
	client, manager := newPhotoBox(t)
	if _, err := db.Table("box_settings").Update(client.Context(), db.Values{"notifications": db.NewJSON(models.Notifications{MediaTagged: true})}); err != nil {
		t.Fatal(err)
	}
	if err := models.ForgetBox(client.Context()); err != nil {
		t.Fatal(err)
	}
	member := client.Create(factories.User)
	class := pastClass(t, client, member)
	photo := classPhoto(t, client, class, manager)

	client.PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": member.ID, "template_key": "media_tagged", "subject": "Tu as été identifié(e) sur une photo"})
}

func TestMembersWhoRefuseTagsAreUntaggedAndCannotBeTagged(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	class := pastClass(t, client, member)
	photo := classPhoto(t, client, class, manager)
	client.PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID})
	client.AssertDatabaseCount("media_tags", 1)

	client.ActingAs(&member).PutJSON("/espace/compte", map[string]any{"photo_tags_refused": true}).
		AssertFlash("toast", "Personne ne pourra plus t'identifier sur les photos")
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "photo_tags_refused": true})
	client.AssertDatabaseCount("media_tags", 0)
	member, _ = model.Find[models.User](client.Context(), member.ID)
	client.ActingAs(&member).Get("/espace/compte").AssertProp("me.photo_tags_refused", true)

	client.ActingAs(&manager).PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID}).
		AssertFlash("error", member.Name()+" ne souhaite pas être identifié(e) sur les photos")
	client.AssertDatabaseCount("media_tags", 0)
	client.Get(fmt.Sprintf("/cours/%d", class.ID)).AssertProp("taggable", []any{})

	client.ActingAs(&member).PutJSON("/espace/compte", map[string]any{"photo_tags_refused": false})
	client.ActingAs(&manager).PostJSON(fmt.Sprintf("/medias/%d/identifications", photo.ID), map[string]any{"user_id": member.ID})
	client.AssertDatabaseCount("media_tags", 1)
}

func TestMembersTagOnlyThePeopleWhoCameWithThem(t *testing.T) {
	client, manager := newPhotoBox(t)
	member := client.Create(factories.User)
	friend := client.Create(factories.User)
	stranger := client.Create(factories.User)
	class := pastClass(t, client, member, friend)
	photo := classPhoto(t, client, class, manager)
	path := fmt.Sprintf("/espace/photos/%d/identifications", photo.ID)

	client.ActingAs(&member).PostJSON(path, map[string]any{"user_id": stranger.ID}).
		AssertFlash("error", "Tu ne peux pas identifier cette personne sur cette photo")
	client.ActingAs(&stranger).PostJSON(path, map[string]any{"user_id": member.ID}).
		AssertFlash("error", "Tu ne peux pas identifier cette personne sur cette photo")
	client.ActingAs(&member).PostJSON(path, map[string]any{"user_id": friend.ID}).AssertFlash("toast", "Personne identifiée")
	client.ActingAs(&member).PostJSON(path, map[string]any{"user_id": member.ID})
	client.AssertDatabaseCount("media_tags", 2)
	client.AssertDatabaseHas("media_tags", db.Values{"user_id": friend.ID, "tagged_by_id": member.ID})
}

func TestDeletingAWorkoutDeletesItsPhotoFiles(t *testing.T) {
	client, _ := newPhotoBox(t)
	w := models.Workout{Date: date.Of(time.Now()), Title: "Grace", Visibility: models.WorkoutCoaches}
	if err := model.Create(client.Context(), &w); err != nil {
		t.Fatal(err)
	}
	client.Upload("/medias", url.Values{"workout_id": {fmt.Sprint(w.ID)}}, photoFile("demo.png")).AssertFlash("toast", "Photo ajoutée")
	m, err := model.Query[models.Media]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("public").AssertExists(m.Path)

	client.Delete(fmt.Sprintf("/programmation/%d", w.ID))
	client.AssertModelMissing(&m)
	client.Disk("public").AssertMissing(m.Path)
}

func TestTheDayEditorShowsTheSessionsPhotos(t *testing.T) {
	client, _ := newPhotoBox(t)
	day := dateOf(time.Now())
	workout := models.Workout{Date: day, Title: "Fran", Visibility: models.WorkoutMembers}
	if err := model.Create(client.Context(), &workout); err != nil {
		t.Fatal(err)
	}
	other := models.Workout{Date: day.AddDays(1), Title: "Grace", Visibility: models.WorkoutMembers}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}
	photo := addMedia(t, client, models.Media{WorkoutID: &workout.ID, Date: day})
	addMedia(t, client, models.Media{WorkoutID: &other.ID, Date: other.Date})

	res := client.Get("/programmation/jours/" + day.Format("2006-01-02")).AssertOK()

	sameIDs(t, "day editor photos", mediaIDs(t, res, "media"), photo)
}
