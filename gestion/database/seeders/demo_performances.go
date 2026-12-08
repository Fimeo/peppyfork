package seeders

import (
	"context"
	"math/rand/v2"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// scoreTypeOf reads how a demo session is scored from the format of its WOD.
func scoreTypeOf(blocks []models.WorkoutBlock) *models.ScoreType {
	for _, b := range blocks {
		if b.Kind != "metcon" {
			continue
		}
		score := models.ScoreReps
		switch b.Format {
		case "for_time", "chipper", "rounds":
			score = models.ScoreTime
		case "amrap":
			score = models.ScoreRoundsReps
		}
		return &score
	}
	return nil
}

func demoWodScores(ctx context.Context, w models.Workout, members []models.User, rng *rand.Rand) error {
	came, err := cameTo(ctx, w, members)
	if err != nil {
		return err
	}
	if len(came) > 0 {
		members = came
	}
	var scores []models.Performance
	// At least one member scores it, so that seeding again leaves it alone...
	for i, m := range members {
		if rng.IntN(100) < 55 && (len(scores) > 0 || i < len(members)-1) {
			continue
		}
		p := models.Performance{UserID: m.ID, WorkoutID: &w.ID, Date: w.Date, ScoreType: *w.ScoreType, RX: rng.IntN(100) < 60, EnteredByID: &m.ID}
		switch p.ScoreType {
		case models.ScoreTime:
			p.Value = int64(300 + rng.IntN(900))
		case models.ScoreRoundsReps:
			p.Value, p.Reps = int64(3+rng.IntN(6)), int64(rng.IntN(20))
		default:
			p.Value = int64(60 + rng.IntN(120))
		}
		scores = append(scores, p)
	}
	if len(scores) == 0 {
		return nil
	}
	return model.CreateMany(ctx, scores)
}

// demoPerformances gives members a few months of progress on the classic lifts and benchmarks,
// part of it noted by a coach on a test day.
func demoPerformances(ctx context.Context, members []models.User, coach models.User, today date.Date, rng *rand.Rand) error {
	exercises, err := model.Query[models.Exercise]().Get(ctx)
	if err != nil {
		return err
	}
	byName := map[string]models.Exercise{}
	for _, e := range exercises {
		byName[e.Name] = e
	}
	plans := []struct {
		name      string
		low, high int64 // first score range
		step      int64 // usual progress between two tries
	}{
		{"Back Squat", 60_000, 120_000, 2_500},
		{"Deadlift", 80_000, 160_000, 5_000},
		{"Clean & Jerk", 40_000, 90_000, 2_500},
		{"Snatch", 30_000, 70_000, 2_500},
		{"Strict Press", 30_000, 60_000, 2_500},
		{"Pull-ups max", 3, 20, 1},
		{"Fran", 240, 600, -15},
		{"2 km rameur", 450, 560, -5},
		{"Cindy", 10, 20, 1},
	}
	var performances []models.Performance
	for i, m := range members {
		for k := 0; k < 4; k++ {
			plan := plans[(i+k*2)%len(plans)]
			exercise, ok := byName[plan.name]
			if !ok {
				continue
			}
			value := plan.low + rng.Int64N(plan.high-plan.low+1)
			if exercise.ScoreType == models.ScoreLoad {
				value -= value % 2_500
			}
			tries := 3 + rng.IntN(3)
			for t := 0; t < tries; t++ {
				day := today.AddDays(-180 + t*180/tries + rng.IntN(20))
				if day.After(today) {
					day = today
				}
				entered := m.ID
				if t == 0 && i%3 == 0 {
					entered = coach.ID
				}
				p := models.Performance{UserID: m.ID, ExerciseID: &exercise.ID, Date: day, ScoreType: exercise.ScoreType, Value: value,
					RX: rng.IntN(100) < 75, EnteredByID: &entered}
				if exercise.ScoreType == models.ScoreRoundsReps {
					p.Reps = int64(rng.IntN(30))
				}
				performances = append(performances, p)
				// Some days are off, most are a little better...
				if rng.IntN(100) < 25 {
					value -= plan.step
				} else {
					value += plan.step * int64(1+rng.IntN(2))
				}
				value = max(value, 1)
			}
		}
	}
	return model.CreateMany(ctx, performances)
}

// performances adds the demo progress to a demo box seeded before performance tracking existed:
// a score type on its WODs, scores on those already done, and a few months of lifts and
// benchmarks. What is already there is left alone, so it can run again...
func performances(ctx context.Context) error {
	members, err := model.Query[models.User]().WhereEq("role", models.Member).WhereEq("status", "active").
		OrderBy("id").Limit(24).Get(ctx)
	if err != nil || len(members) == 0 {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	today := date.TodayIn(ctx, box.Location())
	rng := rand.New(rand.NewPCG(42, 8))

	workouts, err := model.Query[models.Workout]().Get(ctx)
	if err != nil {
		return err
	}
	for _, w := range workouts {
		if w.ScoreType == nil {
			score := scoreTypeOf(w.Blocks.V)
			if score == nil {
				continue
			}
			if err := model.Update(ctx, &w, db.Values{"score_type": *score}); err != nil {
				return err
			}
		}
		scored, err := model.Query[models.Performance]().WhereEq("workout_id", w.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if !scored && !w.Date.After(today) {
			if err := demoWodScores(ctx, w, members, rng); err != nil {
				return err
			}
		}
	}

	if n, err := model.Query[models.Performance]().WhereNotNull("exercise_id").Count(ctx); err != nil || n > 0 {
		return err
	}
	coach, err := model.Query[models.User]().WhereEq("role", models.Coach).OrderBy("id").First(ctx)
	if err != nil {
		return err
	}
	return demoPerformances(ctx, members, coach, today, rng)
}

// cameTo keeps the members booked on a class that followed the session.
func cameTo(ctx context.Context, w models.Workout, members []models.User) ([]models.User, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	loc := box.Location()
	classes, err := model.Query[models.Class]().WhereGe("starts_at", w.Date.In(loc)).WhereLt("starts_at", w.Date.AddDays(1).In(loc)).Get(ctx)
	if err != nil {
		return nil, err
	}
	followed, err := actions.ClassWorkouts(ctx, classes)
	if err != nil {
		return nil, err
	}
	ids := []int64{}
	for id, f := range followed {
		if f.ID == w.ID {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	booked, err := model.Query[models.Booking]().WhereIn("class_id", ids).WhereEq("status", models.Booked).Get(ctx)
	if err != nil {
		return nil, err
	}
	came := []models.User{}
	for _, m := range members {
		for _, b := range booked {
			if b.UserID != nil && *b.UserID == m.ID {
				came = append(came, m)
				break
			}
		}
	}
	return came, nil
}
