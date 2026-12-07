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
		for _, t := range templates {
			if int(t.Weekday) != isoWeekday(day) {
				continue
			}
			startsAt, err := atTime(day, t.StartTime, loc)
			if err != nil {
				return created, err
			}
			if startsAt.Before(date.Now(ctx)) {
				continue
			}
			// A slot gives one class a week, even when that week's class was moved to another day...
			monday := day.AddDays(1 - isoWeekday(day))
			taken, err := model.Query[models.Class]().WhereEq("template_id", t.ID).
				WhereGe("template_day", monday).WhereLt("template_day", monday.AddDays(7)).Exists(ctx)
			if err != nil {
				return created, err
			}
			if taken {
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
			wasBooked := b.Status == models.Booked
			if err := model.Update(ctx, &b, db.Values{"status": models.Cancelled, "cancelled_at": date.Now(ctx), "waitlist_position": nil}); err != nil {
				return err
			}
			if wasBooked && b.SubscriptionID != nil {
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
		return time.Time{}, refuse("L'heure « %s » n'est pas valide (format HH:MM)", hhmm)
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
				CoachNotes: w.CoachNotes, Visibility: models.WorkoutDraft, AuthorID: &authorID, ScoreType: w.ScoreType}
			if err := model.Create(ctx, &copy); err != nil {
				return err
			}
			copied++
		}
		return nil
	})
	return copied, err
}

// SlotChanges tells what became of a weekly slot's upcoming classes once its change was applied...
type SlotChanges struct {
	Updated    int
	Removed    int
	Customized int
	Kept       int
	Notified   int
}

func (c SlotChanges) String() string {
	parts := []string{}
	if c.Updated > 0 {
		parts = append(parts, fmt.Sprintf("%d séance(s) à venir mise(s) à jour", c.Updated))
	}
	if c.Removed > 0 {
		parts = append(parts, fmt.Sprintf("%d séance(s) sans inscrit retirée(s)", c.Removed))
	}
	if c.Kept > 0 {
		parts = append(parts, fmt.Sprintf("%d séance(s) avec des inscrits conservée(s)", c.Kept))
	}
	if c.Customized > 0 {
		parts = append(parts, fmt.Sprintf("%d séance(s) modifiée(s) à la main laissée(s) telle(s) quelle(s)", c.Customized))
	}
	if c.Notified > 0 {
		parts = append(parts, fmt.Sprintf("%d personne(s) prévenue(s) du nouvel horaire", c.Notified))
	}
	if len(parts) == 0 {
		return "aucune séance à venir"
	}
	return strings.Join(parts, ", ")
}

// ApplySlotToUpcomingClasses brings the upcoming classes generated from a weekly slot in line with
// it: same weekday, time, type, coach and capacity. Classes changed by hand are left alone. When the
// slot is switched off, its upcoming classes without anyone booked are removed. With notify, the
// people booked on a class that moves are told...
func ApplySlotToUpcomingClasses(ctx context.Context, slot models.ScheduleTemplate, notify bool) (SlotChanges, error) {
	var changes SlotChanges
	box, err := models.Box(ctx)
	if err != nil {
		return changes, err
	}
	now := date.Now(ctx)
	upcoming := func() *model.Builder[models.Class] {
		return model.Query[models.Class]().WhereEq("template_id", slot.ID).WhereNull("cancelled_at").WhereGt("starts_at", now)
	}
	customized, err := upcoming().WhereEq("customized", true).Count(ctx)
	if err != nil {
		return changes, err
	}
	changes.Customized = int(customized)
	classes, err := upcoming().WhereEq("customized", false).OrderBy("starts_at").Get(ctx)
	if err != nil {
		return changes, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, class := range classes {
			if !slot.Active {
				used, err := model.Query[models.Booking]().WhereEq("class_id", class.ID).Exists(ctx)
				if err != nil {
					return err
				}
				if used {
					changes.Kept++
					continue
				}
				if err := model.Delete(ctx, &class); err != nil {
					return err
				}
				changes.Removed++
				continue
			}

			day := slotDay(class)
			day = day.AddDays(int(slot.Weekday) - isoWeekday(day))
			startsAt, err := atTime(day, slot.StartTime, box.Location())
			if err != nil {
				return err
			}
			if !startsAt.After(now) {
				changes.Kept++
				continue
			}
			grew, from := slot.Capacity > class.Capacity, class.StartsAt
			if err := model.Update(ctx, &class, db.Values{
				"class_type_id": slot.ClassTypeID, "coach_id": slot.CoachID, "template_day": day,
				"starts_at": startsAt, "ends_at": startsAt.Add(time.Duration(slot.DurationMin) * time.Minute),
				"capacity": slot.Capacity,
			}); err != nil {
				return err
			}
			if grew {
				if err := PromoteWaitlist(ctx, class); err != nil {
					return err
				}
			}
			if notify {
				told, err := NotifyClassMoved(ctx, class.ID, from)
				if err != nil {
					return err
				}
				changes.Notified += told
			}
			changes.Updated++
		}
		return nil
	})
	if err != nil || changes.Updated+changes.Removed == 0 {
		return changes, err
	}
	return changes, Record(ctx, "updated", "schedule_template", slot.ID,
		fmt.Sprintf("%s appliqué aux séances à venir : %s", slot.AuditLabel(), changes), nil)
}

func slotDay(class models.Class) date.Date {
	if class.TemplateDay != nil {
		return *class.TemplateDay
	}
	return date.Of(class.StartsAt)
}

func isoWeekday(d date.Date) int {
	if w := int(d.Weekday()); w != 0 {
		return w
	}
	return 7
}

// NotifyClassMoved tells everyone booked or waiting for a class that it now starts at another time,
// and returns how many people were told...
func NotifyClassMoved(ctx context.Context, classID int64, from time.Time) (int, error) {
	class, err := model.Query[models.Class]().With("class_type").Find(ctx, classID)
	if err != nil {
		return 0, err
	}
	if class.StartsAt.Equal(from) || class.IsCancelled() || !class.StartsAt.After(date.Now(ctx)) {
		return 0, nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	bookings, err := model.Query[models.Booking]().With("user").WhereEq("class_id", class.ID).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).Get(ctx)
	if err != nil {
		return 0, err
	}
	vars := classVars(ctx, class, box)
	previous := from.In(box.Location())
	vars["ancienne_date"] = FrenchDate(previous)
	vars["ancienne_heure"] = previous.Format("15h04")
	told := 0
	for _, b := range bookings {
		switch {
		case b.User != nil:
			err = Notify(ctx, "class_moved", *b.User, vars)
		case b.GuestEmail != "":
			err = NotifyAddress(ctx, "class_moved", nil, b.GuestEmail, firstWord(b.GuestName), vars)
		default:
			continue
		}
		if err != nil {
			return told, err
		}
		told++
	}
	return told, nil
}
