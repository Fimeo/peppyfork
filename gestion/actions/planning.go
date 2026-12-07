package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// GenerateClasses creates the classes of the weekly template for the given number of weeks from
// start, skipping those that already exist, and returns how many it created...
func GenerateClasses(ctx context.Context, start date.Date, weeks int) (int, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	templates, err := model.Query[models.ScheduleTemplate]().WhereEq("active", true).Get(ctx)
	if err != nil {
		return 0, err
	}

	created := 0
	loc := box.Location()
	for day := start; day.Before(start.AddDays(weeks * 7)); day = day.AddDays(1) {
		weekday := int64(day.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		for _, t := range templates {
			if t.Weekday != weekday {
				continue
			}
			startsAt, err := atTime(day, t.StartTime, loc)
			if err != nil {
				return created, err
			}
			if startsAt.Before(date.Now(ctx)) {
				continue
			}
			now := date.Now(ctx)
			n, err := db.Table("classes").InsertOrIgnore(ctx, db.Values{
				"class_type_id": t.ClassTypeID,
				"template_id":   t.ID,
				"template_day":  day,
				"coach_id":      t.CoachID,
				"starts_at":     startsAt,
				"ends_at":       startsAt.Add(time.Duration(t.DurationMin) * time.Minute),
				"capacity":      t.Capacity,
				"created_at":    now,
				"updated_at":    now,
			})
			if err != nil {
				return created, err
			}
			created += int(n)
		}
	}
	if created > 0 {
		err = Record(ctx, "generated", "class", 0, fmt.Sprintf("%d cours créés depuis la semaine type", created), nil)
	}

	return created, err
}

// CancelClass cancels a class, frees every booking, gives back the sessions, and tells the members...
func CancelClass(ctx context.Context, class models.Class, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &class, db.Values{"cancelled_at": date.Now(ctx), "cancel_reason": reason}); err != nil {
			return err
		}
		bookings, err := model.Query[models.Booking]().With("user").
			WhereEq("class_id", class.ID).WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).Get(ctx)
		if err != nil {
			return err
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		vars := classVars(ctx, class, box)
		vars["raison"] = reason
		for _, b := range bookings {
			if err := model.Update(ctx, &b, db.Values{"status": models.Cancelled, "cancelled_at": date.Now(ctx)}); err != nil {
				return err
			}
			if b.Status == models.Booked && b.SubscriptionID != nil {
				if _, err := model.Query[models.Subscription]().WhereEq("id", *b.SubscriptionID).WhereNotNull("sessions_left").
					Increment(ctx, "sessions_left", 1); err != nil {
					return err
				}
			}
			if b.User != nil {
				if err := Notify(ctx, "class_cancelled", *b.User, vars); err != nil {
					return err
				}
			} else if b.GuestEmail != "" {
				if err := NotifyAddress(ctx, "class_cancelled", nil, b.GuestEmail, firstWord(b.GuestName), vars); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func atTime(day date.Date, hhmm string, loc *time.Location) (time.Time, error) {
	clock, err := time.Parse("15:04", hhmm)
	if err != nil {
		return time.Time{}, refuse("heure invalide %q", hhmm)
	}
	d := day.In(loc)
	return time.Date(d.Year(), d.Month(), d.Day(), clock.Hour(), clock.Minute(), 0, 0, loc), nil
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return s
}

// CopyWeekProgramming copies a week's sessions onto another week as drafts, skipping the days and
// class types already programmed there...
func CopyWeekProgramming(ctx context.Context, from, to date.Date, authorID int64) (int, error) {
	if from == to {
		return 0, refuse("Choisis une autre semaine que celle affichée")
	}
	source, err := model.Query[models.Workout]().WhereGe("date", from).WhereLt("date", from.AddDays(7)).OrderBy("date").Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(source) == 0 {
		return 0, refuse("Rien n'est programmé cette semaine-là")
	}
	offset := from.DaysUntil(to)
	copied := 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, w := range source {
			day := w.Date.AddDays(offset)
			taken := model.Query[models.Workout]().WhereEq("date", day)
			if w.ClassTypeID == nil {
				taken = taken.WhereNull("class_type_id")
			} else {
				taken = taken.WhereEq("class_type_id", *w.ClassTypeID)
			}
			exists, err := taken.Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			copy := models.Workout{Date: day, ClassTypeID: w.ClassTypeID, Title: w.Title, Blocks: w.Blocks,
				CoachNotes: w.CoachNotes, Visibility: models.WorkoutDraft, AuthorID: &authorID}
			if err := model.Create(ctx, &copy); err != nil {
				return err
			}
			copied++
		}
		return nil
	})
	return copied, err
}
