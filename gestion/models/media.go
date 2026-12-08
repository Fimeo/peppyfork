package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

// MediaKind leaves room for other kinds than photos (videos one day).
type MediaKind string

const Photo MediaKind = "photo"

type MediaVisibility string

const (
	MediaMembers MediaVisibility = "members" // the members, as far as its class or WOD shows to them
	MediaStaff   MediaVisibility = "staff"   // only the team
)

// MediaDisk holds the photos: public, under unguessable names...
const MediaDisk = "public"

// Media is a photo of a day's WOD (a movement demo, the whiteboard) or of a class
// (taken during the session). Its day and class type are copied from its owner for the galleries.
type Media struct {
	ID           int64           `json:"id"`
	Kind         MediaKind       `json:"kind"`
	Path         string          `json:"-"`
	ThumbPath    string          `json:"-" db:",default"`
	Mime         string          `json:"mime"`
	Size         int64           `json:"size"`
	Width        *int64          `json:"width"`
	Height       *int64          `json:"height"`
	Caption      string          `json:"caption" db:",default"`
	UploadedByID *int64          `json:"uploaded_by_id"`
	WorkoutID    *int64          `json:"workout_id"`
	ClassID      *int64          `json:"class_id"`
	Date         date.Date       `json:"date"`
	ClassTypeID  *int64          `json:"class_type_id"`
	Visibility   MediaVisibility `json:"visibility"`
	Position     int64           `json:"position"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Tags       []MediaTag `json:"tags,omitzero" model:"has_many,foreign_key=media_id"`
	ClassType  *ClassType `json:"class_type,omitzero" model:"belongs_to"`
	Class      *Class     `json:"class,omitzero" model:"belongs_to"`
	Workout    *Workout   `json:"workout,omitzero" model:"belongs_to"`
	UploadedBy *User      `json:"uploaded_by,omitzero" model:"belongs_to,foreign_key=uploaded_by_id"`
}

func (Media) TableName() string { return "media" }

func (m Media) AuditLabel() string {
	label := "Photo du " + m.Date.Format("02/01")
	if m.ClassType != nil {
		label += " · " + m.ClassType.Name
	}
	return label
}

func (m Media) URL() string { return "/storage/" + m.Path }

// ThumbURL is a small JPEG of a photo, or the photo itself when none could be made.
func (m Media) ThumbURL() string {
	if m.ThumbPath == "" {
		return m.URL()
	}
	return "/storage/" + m.ThumbPath
}

// DeleteFiles removes the photo, and its thumbnail, from the disk.
func (m Media) DeleteFiles(ctx context.Context) error {
	disk := storage.Use(MediaDisk)
	if m.ThumbPath != "" {
		if err := disk.Delete(ctx, m.ThumbPath); err != nil {
			return err
		}
	}
	return disk.Delete(ctx, m.Path)
}

// MediaTag says a member is in a photo of a class.
type MediaTag struct {
	ID         int64     `json:"id"`
	MediaID    int64     `json:"media_id"`
	UserID     int64     `json:"user_id"`
	TaggedByID *int64    `json:"tagged_by_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// The database drops the media of a deleted WOD or class; their files go with them here...
func (w *Workout) Deleting(ctx context.Context) error {
	return deleteMediaFiles(ctx, "workout_id", w.ID)
}

func (c *Class) Deleting(ctx context.Context) error { return deleteMediaFiles(ctx, "class_id", c.ID) }

func deleteMediaFiles(ctx context.Context, owner string, id int64) error {
	media, err := model.Query[Media]().WhereEq(owner, id).Get(ctx)
	if err != nil {
		return err
	}
	for _, m := range media {
		if err := m.DeleteFiles(ctx); err != nil {
			return err
		}
	}
	return nil
}
