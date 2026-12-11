package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// defaultExercises is the catalogue a new box starts with: the classic lifts, gymnastics maxes,
// cardio tests and benchmark WODs...
var defaultExercises = []models.Exercise{
	{Name: "Back Squat", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Front Squat", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Overhead Squat", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Deadlift", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Strict Press", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Push Press", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Bench Press", Category: "strength", ScoreType: models.ScoreLoad},
	{Name: "Clean & Jerk", Category: "weightlifting", ScoreType: models.ScoreLoad, Description: "Épaulé-jeté"},
	{Name: "Snatch", Category: "weightlifting", ScoreType: models.ScoreLoad, Description: "Arraché"},
	{Name: "Clean", Category: "weightlifting", ScoreType: models.ScoreLoad, Description: "Épaulé"},
	{Name: "Power Clean", Category: "weightlifting", ScoreType: models.ScoreLoad},
	{Name: "Power Snatch", Category: "weightlifting", ScoreType: models.ScoreLoad},
	{Name: "Pull-ups max", Category: "gymnastics", ScoreType: models.ScoreReps, Description: "Tractions sans interruption"},
	{Name: "Handstand push-ups max", Category: "gymnastics", ScoreType: models.ScoreReps},
	{Name: "Toes-to-bar max", Category: "gymnastics", ScoreType: models.ScoreReps},
	{Name: "Muscle-ups max", Category: "gymnastics", ScoreType: models.ScoreReps},
	{Name: "Double unders max", Category: "gymnastics", ScoreType: models.ScoreReps},
	{Name: "500 m rameur", Category: "cardio", ScoreType: models.ScoreTime},
	{Name: "2 km rameur", Category: "cardio", ScoreType: models.ScoreTime},
	{Name: "1 km course", Category: "cardio", ScoreType: models.ScoreTime},
	{Name: "5 km course", Category: "cardio", ScoreType: models.ScoreTime},
	{Name: "Test de Cooper (12 min)", Category: "cardio", ScoreType: models.ScoreDistance, Description: "Distance courue en 12 minutes"},
	{Name: "Assault bike 1 min", Category: "cardio", ScoreType: models.ScoreCalories},
	{Name: "Fran", Category: "benchmark", ScoreType: models.ScoreTime, Description: "21-15-9 thrusters 43/30 kg et tractions"},
	{Name: "Grace", Category: "benchmark", ScoreType: models.ScoreTime, Description: "30 clean & jerks 61/43 kg"},
	{Name: "Isabel", Category: "benchmark", ScoreType: models.ScoreTime, Description: "30 snatchs 61/43 kg"},
	{Name: "Helen", Category: "benchmark", ScoreType: models.ScoreTime, Description: "3 rounds : 400 m course, 21 kettlebell swings 24/16 kg, 12 tractions"},
	{Name: "Diane", Category: "benchmark", ScoreType: models.ScoreTime, Description: "21-15-9 deadlifts 102/70 kg et HSPU"},
	{Name: "Karen", Category: "benchmark", ScoreType: models.ScoreTime, Description: "150 wall balls 9/6 kg"},
	{Name: "Annie", Category: "benchmark", ScoreType: models.ScoreTime, Description: "50-40-30-20-10 double unders et sit-ups"},
	{Name: "Murph", Category: "benchmark", ScoreType: models.ScoreTime, Description: "1,6 km course, 100 tractions, 200 pompes, 300 squats, 1,6 km course"},
	{Name: "Cindy", Category: "benchmark", ScoreType: models.ScoreRoundsReps, Description: "AMRAP 20 min : 5 tractions, 10 pompes, 15 squats"},
	{Name: "Mary", Category: "benchmark", ScoreType: models.ScoreRoundsReps, Description: "AMRAP 20 min : 5 HSPU, 10 pistols, 15 tractions"},
	{Name: "Fight Gone Bad", Category: "benchmark", ScoreType: models.ScoreReps, Description: "3 rounds de 5 stations d'une minute"},
}

// EnsureExercises gives a box without a catalogue the default one; a box that has its own keeps it.
func EnsureExercises(ctx context.Context) error {
	count, err := model.Query[models.Exercise]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	exercises := make([]models.Exercise, len(defaultExercises))
	copy(exercises, defaultExercises)
	return model.CreateMany(ctx, exercises)
}

// LogPerformance saves a result and tells whether it is the member's new personal record on its
// exercise.
func LogPerformance(ctx context.Context, p *models.Performance) (bool, error) {
	if err := checkScore(ctx, p); err != nil {
		return false, err
	}
	if err := model.Create(ctx, p); err != nil {
		return false, err
	}
	if p.ExerciseID == nil {
		return false, nil
	}
	history, err := model.Query[models.Performance]().WhereEq("user_id", p.UserID).WhereEq("exercise_id", *p.ExerciseID).
		OrderBy("date").OrderBy("id").Get(ctx)
	if err != nil {
		return false, err
	}
	models.MarkRecords(history)
	for _, h := range history {
		if h.ID == p.ID {
			return h.IsRecord && len(history) > 1, nil
		}
	}
	return false, nil
}

// PerformanceHistory is everything a member logged, oldest first, their records flagged, as the
// member and the team may both read it: the WOD without its coach notes, who typed it by name only.
func PerformanceHistory(ctx context.Context, memberID int64) ([]models.Performance, error) {
	performances, err := model.Query[models.Performance]().With("exercise", "workout", "entered_by").
		WhereEq("user_id", memberID).OrderBy("date").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	models.MarkRecords(performances)
	for i, p := range performances {
		performances[i].EnteredBy = p.EnteredBy.Card()
		if p.Workout != nil {
			p.Workout.CoachNotes = ""
		}
	}
	return performances, nil
}

// UpdatePerformance changes the score of a result, keeping what it is a result of.
func UpdatePerformance(ctx context.Context, p *models.Performance, changed models.Performance) error {
	changed.ScoreType, changed.UserID = p.ScoreType, p.UserID
	if p.WorkoutID != nil {
		changed.Date = p.Date
	}
	if err := checkScore(ctx, &changed); err != nil {
		return err
	}
	return model.Update(ctx, p, db.Values{"date": changed.Date, "value": changed.Value, "reps": changed.Reps,
		"rx": changed.RX, "note": changed.Note})
}

func checkScore(ctx context.Context, p *models.Performance) error {
	if p.ScoreType != models.ScoreRoundsReps {
		p.Reps = 0
	}
	if p.Value <= 0 && p.Reps <= 0 {
		return refuse("Indique ton score")
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	if p.Date.After(date.TodayIn(ctx, box.Location())) {
		return refuse("Une performance ne peut pas être datée dans le futur")
	}
	return nil
}

// ScoreableWorkouts are the WODs of the days from..to that the member may score: those published
// to members with a score, of a class they came to, or today's when their formula shows the WOD.
func ScoreableWorkouts(ctx context.Context, memberID int64, from, to date.Date) ([]models.Workout, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	loc := box.Location()
	now := date.Now(ctx)
	today := date.TodayIn(ctx, loc)
	if to.After(today) {
		to = today
	}
	workouts, err := model.Query[models.Workout]().WhereEq("visibility", models.WorkoutMembers).WhereNotNull("score_type").
		WhereGe("date", from).WhereLe("date", to).OrderByDesc("date").OrderBy("id").Get(ctx)
	if err != nil || len(workouts) == 0 {
		return []models.Workout{}, err
	}
	attended, err := model.Query[models.Class]().
		WhereRaw(`id in (select class_id from bookings where user_id = ? and status = 'booked' and attendance is distinct from 'absent')`, memberID).
		WhereNull("cancelled_at").WhereGe("starts_at", from.In(loc)).WhereLt("starts_at", to.AddDays(1).In(loc)).
		WhereLe("starts_at", now).Get(ctx)
	if err != nil {
		return nil, err
	}
	followed, err := ClassWorkouts(ctx, attended)
	if err != nil {
		return nil, err
	}
	came := func(w models.Workout) bool {
		for _, f := range followed {
			if f.ID == w.ID {
				return true
			}
		}
		return false
	}
	showsToday := false
	if !to.Before(today) {
		membership, err := MembershipAt(ctx, memberID, now)
		if err != nil {
			return nil, err
		}
		showsToday = membership.ShowWorkout
	}
	revealed := map[int64]bool{}
	if showsToday {
		todays := []models.Workout{}
		for _, w := range workouts {
			if w.Date == today {
				todays = append(todays, w)
			}
		}
		if revealed, err = RevealedWorkouts(ctx, todays, now); err != nil {
			return nil, err
		}
	}
	scoreable := []models.Workout{}
	for _, w := range workouts {
		if came(w) || (w.Date == today && revealed[w.ID]) {
			w.CoachNotes = ""
			scoreable = append(scoreable, w)
		}
	}
	return scoreable, nil
}

// LogExercise records a result on a catalogue exercise, for the member, entered by them or by the
// team. It tells whether the result is a personal record.
func LogExercise(ctx context.Context, memberID int64, by models.User, exerciseID int64, p *models.Performance) (record bool, err error) {
	exercise, err := model.Find[models.Exercise](ctx, exerciseID)
	if err != nil {
		return false, err
	}
	if exercise.Archived {
		return false, refuse("Ce mouvement n'est plus au catalogue")
	}
	p.UserID, p.ExerciseID, p.ScoreType, p.EnteredByID, p.Exercise = memberID, &exercise.ID, exercise.ScoreType, &by.ID, &exercise
	record, err = LogPerformance(ctx, p)
	p.IsRecord = record
	return record, err
}

// OwnPerformance is one of the member's own results, and nobody else's.
func OwnPerformance(ctx context.Context, id, memberID int64) (models.Performance, error) {
	p, err := model.Find[models.Performance](ctx, id)
	if err == nil && p.UserID != memberID {
		err = &db.NotFoundError{Table: "performances"}
	}
	return p, err
}

// Score is what a member types for a WOD.
type Score struct {
	Value int64
	Reps  int64
	RX    bool
	Note  string
}

// ScoreWorkout records a member's own score on a WOD they may score, once.
func ScoreWorkout(ctx context.Context, member models.User, w models.Workout, score Score) (models.Performance, error) {
	allowed, err := CanScore(ctx, member.ID, w)
	if err != nil {
		return models.Performance{}, err
	}
	if !allowed {
		return models.Performance{}, &db.NotFoundError{Table: "workouts"}
	}
	scored, err := model.Query[models.Performance]().WhereEq("workout_id", w.ID).WhereEq("user_id", member.ID).Exists(ctx)
	if err != nil {
		return models.Performance{}, err
	}
	if scored {
		return models.Performance{}, refuse("Ton score sur ce WOD est déjà noté : modifie-le plutôt")
	}
	p := models.Performance{UserID: member.ID, WorkoutID: &w.ID, Date: w.Date, ScoreType: *w.ScoreType, Value: score.Value,
		Reps: score.Reps, RX: score.RX, Note: score.Note, EnteredByID: &member.ID}
	// A benchmark's score also counts on its exercise, unless the coach scores it another way.
	if w.ExerciseID != nil {
		exercise, err := model.Find[models.Exercise](ctx, *w.ExerciseID)
		if err != nil {
			return p, err
		}
		if exercise.ScoreType == p.ScoreType {
			p.ExerciseID = &exercise.ID
		}
	}
	p.IsRecord, err = LogPerformance(ctx, &p)
	return p, err
}

// CanScore tells whether the member may score this WOD.
func CanScore(ctx context.Context, memberID int64, w models.Workout) (bool, error) {
	scoreable, err := ScoreableWorkouts(ctx, memberID, w.Date, w.Date)
	for _, s := range scoreable {
		if s.ID == w.ID {
			return true, err
		}
	}
	return false, err
}

// LeaderboardEntry is one line of a WOD's leaderboard, as members see it: no one else's account
// or notes, only a short name and the score.
type LeaderboardEntry struct {
	Rank      int              `json:"rank"`
	Name      string           `json:"name"`
	ScoreType models.ScoreType `json:"score_type"`
	Value     int64            `json:"value"`
	Reps      int64            `json:"reps"`
	RX        bool             `json:"rx"`
	Mine      bool             `json:"mine"`
}

func Leaderboard(ctx context.Context, workoutID, viewerID int64) ([]LeaderboardEntry, error) {
	scores, err := model.Query[models.Performance]().WhereEq("workout_id", workoutID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	models.Rank(scores)
	ids := make([]int64, len(scores))
	for i, s := range scores {
		ids[i] = s.UserID
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, u := range users {
		names[u.ID] = u.ShortName()
	}
	board := make([]LeaderboardEntry, len(scores))
	for i, s := range scores {
		rank := i + 1
		if i > 0 && !scores[i-1].Beats(s) {
			rank = board[i-1].Rank
		}
		board[i] = LeaderboardEntry{Rank: rank, Name: names[s.UserID], ScoreType: s.ScoreType, Value: s.Value, Reps: s.Reps,
			RX: s.RX, Mine: s.UserID == viewerID}
	}
	return board, nil
}
