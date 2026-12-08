package seeders

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
)

// media gives a demo box a few photos of its latest classes and of a WOD, drawn here rather than
// downloaded, with members tagged on them. A box that already has photos is left alone, so it
// can run again.
func media(ctx context.Context) error {
	if n, err := model.Query[models.Media]().Count(ctx); err != nil || n > 0 {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	loc := box.Location()
	classes, err := model.Query[models.Class]().With("class_type").WhereNull("cancelled_at").
		WhereLt("starts_at", date.Now(ctx)).WhereRaw("exists (select 1 from bookings b where b.class_id = classes.id and b.status = 'booked')").
		OrderByDesc("starts_at").Limit(4).Get(ctx)
	if err != nil {
		return err
	}
	coach, err := model.Query[models.User]().WhereEq("role", models.Coach).OrderBy("id").First(ctx)
	if err != nil {
		return err
	}
	captions := []string{"Échauffement", "En plein WOD", "Photo de groupe", ""}
	for i, class := range classes {
		uploader := coach.ID
		if class.CoachID != nil {
			uploader = *class.CoachID
		}
		booked, err := model.Query[models.Booking]().WhereEq("class_id", class.ID).WhereEq("status", models.Booked).
			WhereNotNull("user_id").OrderBy("id").Limit(3).Get(ctx)
		if err != nil {
			return err
		}
		color := "#d8ff3e"
		if class.ClassType != nil {
			color = class.ClassType.Color
		}
		for k := 0; k < 3-i%2; k++ {
			by := uploader
			// A member who came adds one of the photos...
			if k == 2 && len(booked) > 0 {
				by = *booked[0].UserID
			}
			m := models.Media{ClassID: &class.ID, ClassTypeID: &class.ClassTypeID, Date: date.Of(class.StartsAt.In(loc)),
				Visibility: models.MediaMembers, UploadedByID: &by, Caption: captions[(i+k)%len(captions)]}
			m, err := demoPhoto(ctx, m, color, i*3+k)
			if err != nil {
				return err
			}
			if k == 0 {
				for _, b := range booked[:min(2, len(booked))] {
					tag := models.MediaTag{MediaID: m.ID, UserID: *b.UserID, TaggedByID: &uploader}
					if err := model.Create(ctx, &tag); err != nil {
						return err
					}
				}
			}
		}
	}

	w, err := model.Query[models.Workout]().WhereEq("visibility", models.WorkoutMembers).
		WhereLe("date", date.TodayIn(ctx, loc)).OrderByDesc("date").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	for k, caption := range []string{"Le tableau du jour", "Démo : position de départ"} {
		m := models.Media{WorkoutID: &w.ID, ClassTypeID: w.ClassTypeID, Date: w.Date, Visibility: models.MediaMembers,
			UploadedByID: &coach.ID, Caption: caption}
		if _, err := demoPhoto(ctx, m, "#9db4ff", 20+k); err != nil {
			return err
		}
	}
	return nil
}

// demoPhoto draws a photo-like picture in a colour and stores it as m.
func demoPhoto(ctx context.Context, m models.Media, hex string, seed int) (models.Media, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, drawDemo(hex, seed), &jpeg.Options{Quality: 82}); err != nil {
		return m, err
	}
	m.Kind, m.Mime, m.Size = models.Photo, "image/jpeg", int64(buf.Len())
	name := fmt.Sprintf("demo-%d-%d", seed, m.Date.Day)
	m.Path = "media/" + name + ".jpg"
	disk := storage.Use(models.MediaDisk)
	if err := disk.Put(ctx, m.Path, buf.Bytes()); err != nil {
		return m, err
	}
	var thumb []byte
	m.Width, m.Height, thumb = actions.ImageInfo(bytes.NewReader(buf.Bytes()))
	if thumb != nil {
		m.ThumbPath = "media/thumbs/" + name + ".jpg"
		if err := disk.Put(ctx, m.ThumbPath, thumb); err != nil {
			return m, err
		}
	}
	position, err := actions.NextMediaPosition(ctx, m)
	if err != nil {
		return m, err
	}
	m.Position = position
	return m, model.Create(ctx, &m)
}

// drawDemo paints a dim gradient lit by the colour, with a barbell across it.
func drawDemo(hex string, seed int) image.Image {
	const w, h = 1200, 800
	accent, _ := strconv.ParseUint(hex[1:], 16, 32)
	ar, ag, ab := float64(accent>>16&255), float64(accent>>8&255), float64(accent&255)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	angle := float64(seed) * 0.7
	cx, cy := w/2+int(250*math.Cos(angle)), h/2+int(150*math.Sin(angle))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			d := math.Hypot(float64(x-cx), float64(y-cy)) / 900
			light := math.Max(0, 1-d) * 0.75
			base := 18 + 10*float64(y)/h
			img.Set(x, y, color.RGBA{uint8(base + ar*light), uint8(base + ag*light), uint8(base + ab*light), 255})
		}
	}
	bar := h/2 + (seed%3-1)*120
	fill := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := max(y0, 0); y < min(y1, h); y++ {
			for x := max(x0, 0); x < min(x1, w); x++ {
				img.Set(x, y, c)
			}
		}
	}
	steel, plate := color.RGBA{190, 190, 195, 255}, color.RGBA{12, 12, 14, 255}
	fill(150, bar-6, w-150, bar+6, steel)
	for _, x := range []int{220, 260, w - 300, w - 260} {
		fill(x, bar-110, x+34, bar+110, plate)
	}
	return img
}
