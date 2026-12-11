package actions

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type benchmark struct {
	name, category, format, content string
	capMin                          int64
	score                           models.ScoreType
}

// defaultLibrary is the library a box starts with: the classic Girls and Heroes, and the strength
// tests. Each is a benchmark, tied to its catalogue exercise.
var defaultLibrary = []benchmark{
	{"Fran", "girls", "for_time", "21-15-9\nThrusters 43/30 kg\nTractions", 10, models.ScoreTime},
	{"Grace", "girls", "for_time", "30 clean & jerks 61/43 kg", 8, models.ScoreTime},
	{"Isabel", "girls", "for_time", "30 snatchs 61/43 kg", 8, models.ScoreTime},
	{"Helen", "girls", "rounds", "3 rounds :\n400 m course\n21 kettlebell swings 24/16 kg\n12 tractions", 18, models.ScoreTime},
	{"Diane", "girls", "for_time", "21-15-9\nDeadlifts 102/70 kg\nHandstand push-ups", 12, models.ScoreTime},
	{"Elizabeth", "girls", "for_time", "21-15-9\nCleans 61/43 kg\nRing dips", 12, models.ScoreTime},
	{"Karen", "girls", "for_time", "150 wall balls 9/6 kg", 15, models.ScoreTime},
	{"Annie", "girls", "for_time", "50-40-30-20-10\nDouble unders\nSit-ups", 15, models.ScoreTime},
	{"Jackie", "girls", "for_time", "1000 m rameur\n50 thrusters 20/15 kg\n30 tractions", 15, models.ScoreTime},
	{"Nancy", "girls", "rounds", "5 rounds :\n400 m course\n15 overhead squats 43/30 kg", 25, models.ScoreTime},
	{"Amanda", "girls", "for_time", "9-7-5\nMuscle-ups\nSquat snatchs 61/43 kg", 15, models.ScoreTime},
	{"Angie", "girls", "chipper", "100 tractions\n100 pompes\n100 sit-ups\n100 air squats", 30, models.ScoreTime},
	{"Cindy", "girls", "amrap", "AMRAP 20 min :\n5 tractions\n10 pompes\n15 air squats", 20, models.ScoreRoundsReps},
	{"Mary", "girls", "amrap", "AMRAP 20 min :\n5 handstand push-ups\n10 pistols alternés\n15 tractions", 20, models.ScoreRoundsReps},
	{"Murph", "heroes", "for_time", "1,6 km course\n100 tractions\n200 pompes\n300 air squats\n1,6 km course\n(gilet 9/6 kg en RX)", 60, models.ScoreTime},
	{"DT", "heroes", "rounds", "5 rounds :\n12 deadlifts\n9 hang power cleans\n6 push jerks\n(70/47 kg)", 20, models.ScoreTime},
	{"JT", "heroes", "for_time", "21-15-9\nHandstand push-ups\nRing dips\nPompes", 15, models.ScoreTime},
	{"Michael", "heroes", "rounds", "3 rounds :\n800 m course\n50 back extensions\n50 sit-ups", 40, models.ScoreTime},
	{"Fight Gone Bad", "heroes", "intervals", "3 rounds, 1 min par station puis 1 min de repos :\nWall balls 9/6 kg\nSumo deadlift high pulls 34/25 kg\nBox jumps 50 cm\nPush press 34/25 kg\nRameur (calories)\nScore : total des répétitions", 17, models.ScoreReps},
	{"CrossFit Total", "strength", "sets", "Meilleur de 3 essais sur chaque mouvement :\nBack squat\nStrict press\nDeadlift\nScore : la somme des trois charges", 0, models.ScoreLoad},
}

// EnsureWorkoutLibrary gives a box without a library the default one, adding the benchmarks its
// catalogue lacks; a box that has its own library keeps it.
func EnsureWorkoutLibrary(ctx context.Context) error {
	count, err := model.Query[models.WorkoutTemplate]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	// The catalogue first: it is only seeded while empty, and the benchmarks would fill it.
	if err := EnsureExercises(ctx); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, b := range defaultLibrary {
			exercise, err := model.Query[models.Exercise]().WhereEq("name", b.name).First(ctx)
			if errors.Is(err, sql.ErrNoRows) {
				exercise = models.Exercise{Name: b.name, Category: "benchmark", ScoreType: b.score}
				err = model.Create(ctx, &exercise)
			}
			if err != nil {
				return err
			}
			kind, title := "metcon", "WOD"
			if b.category == "strength" {
				kind, title = "strength", "Force"
			}
			block := models.WorkoutBlock{Kind: kind, Title: title, Format: b.format, Content: b.content}
			if b.capMin > 0 {
				block.TimeCapMin = &b.capMin
			}
			score := exercise.ScoreType
			err = model.Create(ctx, &models.WorkoutTemplate{Name: b.name, Category: b.category,
				Blocks: db.NewJSON([]models.WorkoutBlock{block}), ScoreType: &score, ExerciseID: &exercise.ID})
			if err != nil {
				return err
			}
		}
		return nil
	})
}
