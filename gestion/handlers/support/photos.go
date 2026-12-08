package support

import (
	"context"
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// MaxPhotoBytes is what a photo may weigh once the browser has resized it: a safety net, the
// page sends far less.
const MaxPhotoBytes = 8 << 20

var photoTypes = []string{"image/jpeg", "image/png", "image/webp"}

// PhotoFiles checks a batch of photos: JPEG, PNG or WebP by their contents, 8 MB at most each.
func PhotoFiles() rule.EachRule {
	return rule.Each(rule.Func(func(_ context.Context, field validation.Field) error {
		file, ok := field.File()
		if !ok {
			return field.Fail("Choisis une photo.")
		}
		switch mime := file.ContentType(); {
		case mime == "image/heic" || mime == "image/heif":
			return field.Fail("Les photos HEIC ne sont pas acceptées : envoie-la en JPG, PNG ou WebP.")
		case !slices.Contains(photoTypes, mime):
			return field.Fail("Seules les photos JPG, PNG ou WebP sont acceptées.")
		case file.Size() > MaxPhotoBytes:
			return field.Fail("Une photo ne doit pas dépasser 8 Mo.")
		}
		return nil
	}))
}

// PhotoLimits lets a request carry a batch of photos.
var PhotoLimits = web.Limits{Uploads: 170 << 20}

// StorePhotos keeps each uploaded photo as a copy of base, with the caption given.
func StorePhotos(r *web.Request, files []*web.Upload, base models.Media) error {
	for _, upload := range files {
		file, err := upload.Open()
		if err != nil {
			return err
		}
		_, err = actions.StorePhoto(r, file, upload.ContentType(), upload.Extension(), upload.Size, base)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
