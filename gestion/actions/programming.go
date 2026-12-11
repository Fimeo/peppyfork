package actions

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

// ClassWorkouts finds the session each class follows: its own if it has one, else the one of its
// class type for its day, else the day's session written for every class. The session is the most
// precise one whatever its visibility, so a class whose own session is still a draft shows none
// rather than the one it replaces. Classes without a session are left out of the map.
func ClassWorkouts(ctx context.Context, classes []models.Class) (map[int64]models.Workout, error) {
	found := map[int64]models.Workout{}
	if len(classes) == 0 {
		return found, nil
	}
	if on, err := features.On(ctx, features.Programming); err != nil || !on {
		return found, err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	loc := box.Location()
	ids, days := make([]int64, len(classes)), []date.Date{}
	for i, c := range classes {
		ids[i] = c.ID
		days = append(days, date.Of(c.StartsAt.In(loc)))
	}
	workouts, err := model.Query[models.Workout]().
		WhereGroup(func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
			return q.WhereIn("class_id", ids).OrWhereGroup(func(q *model.Builder[models.Workout]) *model.Builder[models.Workout] {
				return q.WhereNull("class_id").WhereIn("date", days)
			})
		}).Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, c := range classes {
		day := date.Of(c.StartsAt.In(loc))
		best := 0
		for _, w := range workouts {
			rank := 0
			switch {
			case w.ClassID != nil:
				if *w.ClassID == c.ID {
					rank = 3
				}
			case w.Date != day:
			case w.ClassTypeID == nil:
				rank = 1
			case *w.ClassTypeID == c.ClassTypeID:
				rank = 2
			}
			if rank > best {
				best, found[c.ID] = rank, w
			}
		}
	}
	return found, nil
}

// WorkoutOf is the session a class follows, if any.
func WorkoutOf(ctx context.Context, class models.Class) (*models.Workout, error) {
	found, err := ClassWorkouts(ctx, []models.Class{class})
	if w, ok := found[class.ID]; ok {
		return &w, err
	}
	return nil, err
}

// CreateWorkout adds a session to the programming. See placeWorkout.
func CreateWorkout(ctx context.Context, w *models.Workout) error {
	if err := placeWorkout(ctx, w); err != nil {
		return err
	}
	err := model.Create(ctx, w)
	if db.IsUniqueViolation(err) {
		return slotTaken(ctx, *w)
	}
	return err
}

// UpdateWorkout rewrites a session with what next holds. A class's own session stays with its
// class.
func UpdateWorkout(ctx context.Context, w *models.Workout, next models.Workout) error {
	next.ID, next.ClassID = w.ID, w.ClassID
	if err := placeWorkout(ctx, &next); err != nil {
		return err
	}
	err := model.Update(ctx, w, db.Values{"date": next.Date, "class_type_id": next.ClassTypeID, "title": next.Title, "focus": next.Focus,
		"blocks": next.Blocks, "coach_notes": next.CoachNotes, "visibility": next.Visibility, "score_type": next.ScoreType,
		"exercise_id": next.ExerciseID})
	if db.IsUniqueViolation(err) {
		return slotTaken(ctx, next)
	}
	return err
}

// placeWorkout sets the day and type of a class's own session from its class, and checks that its
// day and type, or its class, have no other session.
func placeWorkout(ctx context.Context, w *models.Workout) error {
	if w.ClassID != nil {
		class, err := model.Find[models.Class](ctx, *w.ClassID)
		if err != nil {
			return err
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		w.Date, w.ClassTypeID = date.Of(class.StartsAt.In(box.Location())), &class.ClassTypeID
	}
	taken := model.Query[models.Workout]().WhereNe("id", w.ID)
	switch {
	case w.ClassID != nil:
		taken = taken.WhereEq("class_id", *w.ClassID)
	case w.ClassTypeID != nil:
		taken = taken.WhereNull("class_id").WhereEq("date", w.Date).WhereEq("class_type_id", *w.ClassTypeID)
	default:
		taken = taken.WhereNull("class_id").WhereEq("date", w.Date).WhereNull("class_type_id")
	}
	exists, err := taken.Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return slotTaken(ctx, *w)
	}
	return nil
}

func slotTaken(ctx context.Context, w models.Workout) error {
	day := FrenchDate(w.Date.In(time.UTC))
	switch {
	case w.ClassID != nil:
		return refuse("Ce cours a déjà sa propre séance : modifie-la plutôt")
	case w.ClassTypeID != nil:
		t, err := model.Find[models.ClassType](ctx, *w.ClassTypeID)
		if err != nil {
			return err
		}
		return refuse("Le %s du %s est déjà programmé : modifie sa séance plutôt que d'en créer une autre", t.Name, day)
	default:
		return refuse("Une séance pour tous les cours existe déjà le %s", day)
	}
}

// OwnWorkout gives a class its own session, starting from the one it followed so far (unless that
// one is a draft the author may not read).
func OwnWorkout(ctx context.Context, class models.Class, author *models.User) (models.Workout, error) {
	if class.IsCancelled() {
		return models.Workout{}, refuse("Ce cours est annulé")
	}
	w := models.Workout{ClassID: &class.ID, Visibility: models.WorkoutDraft, AuthorID: &author.ID}
	from, err := WorkoutOf(ctx, class)
	if err != nil {
		return w, err
	}
	if from != nil && from.ClassID != nil {
		return w, refuse("Ce cours a déjà sa propre séance")
	}
	if from != nil && from.VisibleTo(author) {
		w.Title, w.Focus, w.Blocks, w.CoachNotes, w.Visibility = from.Title, from.Focus, from.Blocks, from.CoachNotes, from.Visibility
		w.ScoreType, w.ExerciseID = from.ScoreType, from.ExerciseID
	}
	if w.Blocks.V == nil {
		w.Blocks = db.NewJSON([]models.WorkoutBlock{})
	}
	return w, CreateWorkout(ctx, &w)
}

// FollowClass keeps a class's own session on the class's day and type once the class has moved:
// it was written for that class, wherever it goes.
func FollowClass(ctx context.Context, class models.Class) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	_, err = model.Query[models.Workout]().WhereEq("class_id", class.ID).
		Update(ctx, db.Values{"date": date.Of(class.StartsAt.In(box.Location())), "class_type_id": class.ClassTypeID})
	return err
}

// CopyWeekProgramming copies a week's sessions onto another week as drafts, skipping the days and
// class types already programmed there. A class's own session goes to the class at the same time
// and of the same type that week, and is left out when there is none...
func CopyWeekProgramming(ctx context.Context, from, to date.Date, authorID int64) (int, error) {
	if from == to {
		return 0, refuse("Choisis une autre semaine que celle affichée")
	}
	source, err := model.Query[models.Workout]().With("class").WhereGe("date", from).WhereLt("date", from.AddDays(7)).
		OrderBy("date").OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(source) == 0 {
		return 0, refuse("Rien n'est programmé cette semaine-là")
	}
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	offset := from.DaysUntil(to)
	copied := 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, w := range source {
			copy := models.Workout{Date: w.Date.AddDays(offset), ClassTypeID: w.ClassTypeID, Title: w.Title, Focus: w.Focus, Blocks: w.Blocks,
				CoachNotes: w.CoachNotes, Visibility: models.WorkoutDraft, AuthorID: &authorID, ScoreType: w.ScoreType, ExerciseID: w.ExerciseID}
			if w.Class != nil {
				class, err := sameClassOn(ctx, *w.Class, offset, box.Location())
				if errors.Is(err, sql.ErrNoRows) {
					continue
				}
				if err != nil {
					return err
				}
				copy.ClassID = &class.ID
			}
			err := CreateWorkout(ctx, &copy)
			if _, refused := errors.AsType[Refusal](err); refused {
				continue
			}
			if err != nil {
				return err
			}
			copied++
		}
		return nil
	})
	return copied, err
}

func sameClassOn(ctx context.Context, class models.Class, days int, loc *time.Location) (models.Class, error) {
	at := class.StartsAt.In(loc)
	at = time.Date(at.Year(), at.Month(), at.Day()+days, at.Hour(), at.Minute(), 0, 0, loc)
	return model.Query[models.Class]().WhereEq("class_type_id", class.ClassTypeID).WhereEq("starts_at", at).
		WhereNull("cancelled_at").First(ctx)
}

// RevealRules are the moments members may read a session published to them: as soon as it is
// published, from 18:00 the day before, on the day itself, or once the classes following it are over.
var RevealRules = []string{"immediate", "day_before", "same_day", "after_class"}

// WorkoutRevealed tells whether members may read the detail of a session at now. See RevealedWorkouts.
func WorkoutRevealed(ctx context.Context, w models.Workout, now time.Time) (bool, error) {
	revealed, err := RevealedWorkouts(ctx, []models.Workout{w}, now)
	return revealed[w.ID], err
}

// RevealedWorkouts tells, for each session, whether members may read its detail at now, by the rule
// of its class type, or else the box's. Until then they only see its theme. "after_class" waits for
// the end of the day's last class following the session, so that nobody coming later knows it in
// advance; a session no class follows that day waits for the end of the day.
func RevealedWorkouts(ctx context.Context, workouts []models.Workout, now time.Time) (map[int64]bool, error) {
	revealed := map[int64]bool{}
	if len(workouts) == 0 {
		return revealed, nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	types, err := model.Query[models.ClassType]().Get(ctx)
	if err != nil {
		return nil, err
	}
	rules := map[int64]string{}
	for _, t := range types {
		rules[t.ID] = t.WodReveal
	}
	loc := box.Location()
	ends := map[date.Date]map[int64]time.Time{}
	for _, w := range workouts {
		rule := box.WodReveal
		if w.ClassTypeID != nil && rules[*w.ClassTypeID] != "" {
			rule = rules[*w.ClassTypeID]
		}
		if rule != "after_class" || now.Before(w.Date.In(loc)) || !now.Before(w.Date.AddDays(1).In(loc)) {
			revealed[w.ID] = box.Reveals(rule, w.Date, now)
			continue
		}
		if _, known := ends[w.Date]; !known {
			if ends[w.Date], err = sessionEnds(ctx, w.Date, loc); err != nil {
				return nil, err
			}
		}
		end, followed := ends[w.Date][w.ID]
		if !followed {
			end = w.Date.AddDays(1).In(loc)
		}
		revealed[w.ID] = !now.Before(end)
	}
	return revealed, nil
}

// sessionEnds is, for each session of the day, the end of the last class following it.
func sessionEnds(ctx context.Context, day date.Date, loc *time.Location) (map[int64]time.Time, error) {
	classes, err := model.Query[models.Class]().WhereNull("cancelled_at").
		WhereGe("starts_at", day.In(loc)).WhereLt("starts_at", day.AddDays(1).In(loc)).Get(ctx)
	if err != nil {
		return nil, err
	}
	followed, err := ClassWorkouts(ctx, classes)
	if err != nil {
		return nil, err
	}
	ends := map[int64]time.Time{}
	for _, c := range classes {
		if w, ok := followed[c.ID]; ok && c.EndsAt.After(ends[w.ID]) {
			ends[w.ID] = c.EndsAt
		}
	}
	return ends, nil
}
