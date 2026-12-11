package actions

import (
	"cmp"
	"context"
	"io"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"

	"app/features"
	"app/models"
)

// MediaItem is a photo as a page shows it to viewer: its files' URLs, the class or WOD it is of,
// who is tagged in it, and whether viewer may delete it. Members see the tagged people by short
// name and never who added it.
type MediaItem struct {
	models.Media
	URL        string            `json:"url"`
	ThumbURL   string            `json:"thumb_url"`
	StartsAt   *time.Time        `json:"starts_at"`
	ClassTitle string            `json:"class_title"`
	Tags       []MediaTagItem    `json:"tags"`
	UploadedBy *models.User      `json:"uploaded_by"`
	CanDelete  bool              `json:"can_delete"`
	ClassType  *models.ClassType `json:"class_type"`
}

type MediaTagItem struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
}

// MediaRelations are what MediaItems needs loaded.
var MediaRelations = []string{"tags.user", "class_type", "class", "uploaded_by"}

func MediaItems(media []models.Media, viewer *models.User) []MediaItem {
	forStaff := viewer.IsStaff()
	items := make([]MediaItem, len(media))
	for i, m := range media {
		item := MediaItem{Media: m, URL: m.URL(), ThumbURL: m.ThumbURL(), Tags: []MediaTagItem{}, ClassType: m.ClassType,
			CanDelete: CanDeleteMedia(viewer, m, m.UploadedBy)}
		if m.Class != nil {
			item.StartsAt, item.ClassTitle = &m.Class.StartsAt, m.Class.Title
		}
		for _, t := range m.Tags {
			if t.User == nil {
				continue
			}
			name := t.User.ShortName()
			if forStaff {
				name = t.User.Name()
			}
			item.Tags = append(item.Tags, MediaTagItem{ID: t.ID, UserID: t.UserID, Name: name})
		}
		if forStaff {
			item.UploadedBy = m.UploadedBy.Card()
		} else {
			item.UploadedByID = nil
		}
		item.Media.Tags, item.Media.Class, item.Media.UploadedBy, item.Media.ClassType, item.Media.Workout = nil, nil, nil, nil, nil
		items[i] = item
	}
	return items
}

// ListMedia reads the photos of q, as arranged, as viewer sees them.
func ListMedia(ctx context.Context, q *model.Builder[models.Media], viewer *models.User) ([]MediaItem, error) {
	if on, err := features.On(ctx, features.Gallery); err != nil || !on {
		return []MediaItem{}, err
	}
	media, err := Ordered(q).Get(ctx)
	if err != nil {
		return nil, err
	}
	return MediaItems(media, viewer), nil
}

// MemberMedia are the photos a member may see: shown to members, of a class that was
// not cancelled and is in their planning, or of a WOD published to members that their formula
// shows and the box has revealed.
func MemberMedia(ctx context.Context, memberID int64) (*model.Builder[models.Media], error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	membership, err := MembershipAt(ctx, memberID, now)
	if err != nil {
		return nil, err
	}
	q := model.Query[models.Media]().WhereEq("media.visibility", models.MediaMembers)
	classes := "media.class_id in (select id from classes where cancelled_at is null and starts_at < ?)"
	if !membership.ShowWorkout {
		return q.WhereRaw(classes, box.PlanningVisibleUntil(now)), nil
	}
	// Past days are revealed whatever the rule; from today on, each session by its own rule.
	today := date.TodayIn(ctx, box.Location())
	coming, err := model.Query[models.Workout]().WhereEq("visibility", models.WorkoutMembers).WhereGe("date", today).
		WhereRaw("id in (select workout_id from media where workout_id is not null)").Get(ctx)
	if err != nil {
		return nil, err
	}
	revealed, err := RevealedWorkouts(ctx, coming, now)
	if err != nil {
		return nil, err
	}
	shown := []any{box.PlanningVisibleUntil(now), models.WorkoutMembers, today}
	ids := ""
	for _, w := range coming {
		if revealed[w.ID] {
			ids += ",?"
			shown = append(shown, w.ID)
		}
	}
	wods := "media.workout_id in (select id from workouts where visibility = ? and date < ?)"
	if ids != "" {
		wods += " or media.workout_id in (" + ids[1:] + ")"
	}
	return q.WhereRaw("("+classes+" or "+wods+")", shown...), nil
}

// TeamMedia are the photos the team sees: all of them, but a coach not those of
// another's draft WOD.
func TeamMedia(user *models.User) *model.Builder[models.Media] {
	q := model.Query[models.Media]()
	if user.IsAdmin() {
		return q
	}
	return q.WhereRaw("(media.workout_id is null or media.workout_id in (select id from workouts where visibility <> 'draft' or author_id = ?))", user.ID)
}

// OfDayAndType narrows media to a day, and to a class type when one is given (a WOD for every
// class type shows all of its day's classes).
func OfDayAndType(q *model.Builder[models.Media], day date.Date, classTypeID *int64) *model.Builder[models.Media] {
	q = q.WhereEq("media.date", day)
	if classTypeID != nil {
		q = q.WhereEq("media.class_type_id", *classTypeID)
	}
	return q
}

// Ordered sorts an owner's media as the team arranged them.
func Ordered(q *model.Builder[models.Media]) *model.Builder[models.Media] {
	return q.With(MediaRelations...).OrderBy("media.position").OrderBy("media.id")
}

// Newest sorts media for the galleries: the latest day first, then by class, as arranged.
func Newest(q *model.Builder[models.Media]) *model.Builder[models.Media] {
	return q.With(MediaRelations...).OrderByDesc("media.date").
		OrderByRaw("(select starts_at from classes where classes.id = media.class_id) desc nulls first").
		OrderBy("media.position").OrderBy("media.id")
}

// NextMediaPosition puts a new upload after its owner's others.
func NextMediaPosition(ctx context.Context, m models.Media) (int64, error) {
	q := db.Table("media")
	if m.ClassID != nil {
		q = q.WhereEq("class_id", *m.ClassID)
	} else {
		q = q.WhereEq("workout_id", *m.WorkoutID)
	}
	last, err := q.Max[*int64](ctx, "position")
	if err != nil || last == nil {
		return 0, err
	}
	if last == nil {
		return 0, nil
	}
	return *last + 1, nil
}

// MoveMedia puts a photo at position among its owner's others, the others closing up.
func MoveMedia(ctx context.Context, m models.Media, position int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := model.Query[models.Media]()
		if m.ClassID != nil {
			q = q.WhereEq("class_id", *m.ClassID)
		} else {
			q = q.WhereEq("workout_id", *m.WorkoutID)
		}
		siblings, err := q.OrderBy("position").OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		order := make([]models.Media, 0, len(siblings))
		for _, s := range siblings {
			if s.ID != m.ID {
				order = append(order, s)
			}
		}
		position = min(max(position, 0), len(order))
		order = append(order[:position], append([]models.Media{m}, order[position:]...)...)
		for i, s := range order {
			if s.Position == int64(i) {
				continue
			}
			if _, err := db.Table("media").WhereEq("id", s.ID).Update(ctx, db.Values{"position": i}); err != nil {
				return err
			}
		}
		return nil
	})
}

// TagMember says a member is in a class photo, and tells them when the box wants it. A member
// may tag only the people who came to that class with them.
func TagMember(ctx context.Context, m models.Media, memberID int64, by *models.User) error {
	if m.ClassID == nil {
		return refuse("On n'identifie les adhérents que sur les photos d'un cours")
	}
	member, err := model.Find[models.User](ctx, memberID)
	if err != nil {
		return err
	}
	if member.Role != models.Member || member.Status != "active" {
		return refuse("Seuls les adhérents actifs peuvent être identifiés")
	}
	if !by.IsStaff() {
		came, err := CameTo(ctx, *m.ClassID, by.ID, member.ID)
		if err != nil {
			return err
		}
		if !came || member.PhotoTagsRefused {
			return refuse("Tu ne peux pas identifier cette personne sur cette photo")
		}
	}
	if member.PhotoTagsRefused {
		return refuse("%s ne souhaite pas être identifié(e) sur les photos", member.Name())
	}
	tag, created, err := model.FirstOrCreate[models.MediaTag](ctx,
		db.Values{"media_id": m.ID, "user_id": member.ID}, db.Values{"tagged_by_id": by.ID})
	if err != nil || !created || tag.ID == 0 {
		return err
	}
	class, err := model.Query[models.Class]().With("class_type").Find(ctx, *m.ClassID)
	if err != nil {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	vars := classVars(ctx, class, box)
	vars["lien"] = appURL(ctx, "/espace/galerie?mes=1")
	return Notify(ctx, "media_tagged", member, vars)
}

// RefusePhotoTags records whether the member lets the team tag them, and removes their tags when not.
func RefusePhotoTags(ctx context.Context, memberID int64, refused bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		member, err := model.Find[models.User](ctx, memberID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &member, db.Values{"photo_tags_refused": refused}); err != nil {
			return err
		}
		if !refused {
			return nil
		}
		_, err = model.Query[models.MediaTag]().WhereEq("user_id", member.ID).Delete(ctx)
		return err
	})
}

// TaggablePerson is someone the team may tag on a class photo, those booked in it first.
type TaggablePerson struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Booked bool   `json:"booked"`
}

func TaggablePeople(ctx context.Context, classID int64) ([]TaggablePerson, error) {
	people, err := db.Select[TaggablePerson](ctx, `select u.id, trim(u.first_name || ' ' || u.last_name) as name,
		exists (select 1 from bookings b where b.class_id = ? and b.user_id = u.id and b.status = 'booked') as booked
		from users u where u.role = 'member' and u.status = 'active' and not u.photo_tags_refused
		order by 3 desc, u.first_name, u.last_name`, classID)
	if people == nil {
		people = []TaggablePerson{}
	}
	return people, err
}

// CameTo tells whether all these people were booked in the class and not marked absent.
func CameTo(ctx context.Context, classID int64, userIDs ...int64) (bool, error) {
	slices.Sort(userIDs)
	userIDs = slices.Compact(userIDs)
	n, err := model.Query[models.Booking]().WhereEq("class_id", classID).WhereIn("user_id", userIDs).
		WhereEq("status", models.Booked).WhereRaw("attendance is distinct from 'absent'").Count(ctx)
	return int(n) == len(userIDs), err
}

// MaxMemberPhotos is how many photos a member may add to one class.
const MaxMemberPhotos = 10

// CheckMemberPhotos lets a member add count photos to a class they came to, once it has started,
// up to MaxMemberPhotos.
func CheckMemberPhotos(ctx context.Context, memberID int64, class models.Class, count int) error {
	if on, err := features.On(ctx, features.Gallery); err != nil || !on {
		return cmp.Or(err, refuse("La galerie photo n'est pas activée pour la box"))
	}
	came, err := CameTo(ctx, class.ID, memberID)
	if err != nil {
		return err
	}
	if !came || class.IsCancelled() {
		return refuse("Tu peux ajouter des photos seulement aux cours auxquels tu as participé")
	}
	if date.Now(ctx).Before(class.StartsAt) {
		return refuse("Tu pourras ajouter des photos une fois le cours commencé")
	}
	already, err := model.Query[models.Media]().WhereEq("class_id", class.ID).WhereEq("uploaded_by_id", memberID).Count(ctx)
	if err != nil {
		return err
	}
	if int(already)+count > MaxMemberPhotos {
		return refuse("%d photos maximum par cours : tu en as déjà ajouté %d", MaxMemberPhotos, already)
	}
	return nil
}

// CanDeleteMedia lets everyone delete their own photos, managers any, and coaches the members'
// too, to moderate them. uploader is who added it, nil when their account is gone.
func CanDeleteMedia(user *models.User, m models.Media, uploader *models.User) bool {
	switch {
	case m.UploadedByID != nil && *m.UploadedByID == user.ID, user.IsAdmin():
		return true
	case user.IsStaff():
		return uploader == nil || uploader.Role == models.Member
	}
	return false
}

// StorePhoto keeps an uploaded photo on the media disk, with its size and thumbnail, and adds it
// last among its owner's.
func StorePhoto(ctx context.Context, file io.ReadSeeker, mime, extension string, size int64, m models.Media) (models.Media, error) {
	disk := storage.Use(models.MediaDisk)
	name := str.Random(40)
	m.Kind, m.Mime, m.Size = models.Photo, mime, size
	m.Path = "media/" + name + "." + extension
	if err := disk.WriteStream(ctx, m.Path, file); err != nil {
		return m, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return m, err
	}
	var thumb []byte
	m.Width, m.Height, thumb = ImageInfo(file)
	if thumb != nil {
		m.ThumbPath = "media/thumbs/" + name + ".jpg"
		if err := disk.Put(ctx, m.ThumbPath, thumb); err != nil {
			return m, err
		}
	}
	position, err := NextMediaPosition(ctx, m)
	if err != nil {
		return m, err
	}
	m.Position = position
	return m, model.Create(ctx, &m)
}

// ClassMedia is a new photo of a class, dated and typed as the class.
func ClassMedia(ctx context.Context, class models.Class, by *models.User) (models.Media, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return models.Media{}, err
	}
	return models.Media{ClassID: &class.ID, Date: date.Of(class.StartsAt.In(box.Location())), ClassTypeID: &class.ClassTypeID,
		Visibility: models.MediaMembers, UploadedByID: &by.ID}, nil
}

// WorkoutMedia is a new illustration of a WOD.
func WorkoutMedia(w models.Workout, by *models.User) models.Media {
	return models.Media{WorkoutID: &w.ID, Date: w.Date, ClassTypeID: w.ClassTypeID, Visibility: models.MediaMembers, UploadedByID: &by.ID}
}

// ClassmatesToTag are the people a member who came to a class may tag on its photos: the others
// who came, by short name, unless they refuse to be tagged.
func ClassmatesToTag(ctx context.Context, classID int64) ([]TaggablePerson, error) {
	people, err := db.Select[TaggablePerson](ctx, `select u.id, u.first_name || coalesce(' ' || nullif(left(u.last_name, 1), '') || '.', '') as name, true as booked
		from users u join bookings b on b.user_id = u.id
		where b.class_id = ? and b.status = 'booked' and b.attendance is distinct from 'absent'
		and u.role = 'member' and not u.photo_tags_refused order by u.first_name, u.last_name`, classID)
	if people == nil {
		people = []TaggablePerson{}
	}
	return people, err
}
