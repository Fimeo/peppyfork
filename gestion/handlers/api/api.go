// Package api holds what the member REST API's handlers share: the JSON shapes of a class, a
// booking, a session and of the people a member sees, and the period a list covers.
package api

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Person is someone else at the box as a member sees them: a name and a colour, no contact.
type Person struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Color     string `json:"color"`
}

func PersonOf(u *models.User) *Person {
	if u == nil {
		return nil
	}
	return &Person{ID: u.ID, FirstName: u.FirstName, LastName: u.LastName, Color: u.Color}
}

type ClassType struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

func ClassTypeOf(t *models.ClassType) *ClassType {
	if t == nil {
		return nil
	}
	return &ClassType{ID: t.ID, Name: t.Name, Color: t.Color}
}

type Booking struct {
	ID               int64      `json:"id"`
	ClassID          int64      `json:"class_id"`
	Status           string     `json:"status"`
	WaitlistPosition *int64     `json:"waitlist_position"`
	Attendance       *string    `json:"attendance"`
	CheckedInAt      *time.Time `json:"checked_in_at"`
	Late             bool       `json:"late"`
	CreatedAt        time.Time  `json:"created_at"`
	CancelledAt      *time.Time `json:"cancelled_at"`
}

func BookingOf(b models.Booking) *Booking {
	return &Booking{ID: b.ID, ClassID: b.ClassID, Status: string(b.Status), WaitlistPosition: b.WaitlistPosition,
		Attendance: b.Attendance, CheckedInAt: b.CheckedInAt, Late: b.Status == models.LateCancel,
		CreatedAt: b.CreatedAt, CancelledAt: b.CancelledAt}
}

type Class struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Type         *ClassType `json:"type"`
	StartsAt     time.Time  `json:"starts_at"`
	EndsAt       time.Time  `json:"ends_at"`
	Capacity     int64      `json:"capacity"`
	Booked       int64      `json:"booked"`
	Waitlisted   int64      `json:"waitlisted"`
	Coach        *Person    `json:"coach"`
	Cancelled    bool       `json:"cancelled"`
	CancelReason string     `json:"cancel_reason"`
	Booking      *Booking   `json:"booking"`
}

// Classes presents the classes, loaded with their type and coach, with how many come, how many
// wait, and the member's own active booking.
func Classes(ctx context.Context, classes []models.Class, memberID int64) ([]Class, error) {
	ids := make([]int64, len(classes))
	for i, c := range classes {
		ids[i] = c.ID
	}
	active, err := model.Query[models.Booking]().WhereIn("class_id", ids).
		WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).Get(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]Class, len(classes))
	for i, c := range classes {
		list[i] = ClassOf(c)
		for _, b := range active {
			if b.ClassID != c.ID {
				continue
			}
			if b.Status == models.Booked {
				list[i].Booked++
			} else {
				list[i].Waitlisted++
			}
			if b.UserID != nil && *b.UserID == memberID {
				list[i].Booking = BookingOf(b)
			}
		}
	}
	return list, nil
}

// ClassOf presents a class alone, without its bookings.
func ClassOf(c models.Class) Class {
	title := c.Title
	if title == "" && c.ClassType != nil {
		title = c.ClassType.Name
	}
	return Class{ID: c.ID, Title: title, Type: ClassTypeOf(c.ClassType), StartsAt: c.StartsAt, EndsAt: c.EndsAt,
		Capacity: c.Capacity, Coach: PersonOf(c.Coach), Cancelled: c.IsCancelled(), CancelReason: c.CancelReason}
}

type Workout struct {
	ID        int64                 `json:"id"`
	Date      date.Date             `json:"date"`
	Title     string                `json:"title"`
	Type      *ClassType            `json:"type"`
	ClassID   *int64                `json:"class_id"`
	Blocks    []models.WorkoutBlock `json:"blocks"`
	ScoreType *models.ScoreType     `json:"score_type"`
	CanScore  bool                  `json:"can_score"`
	MyScore   *Performance          `json:"my_score"`
}

// WorkoutOf presents a session as members read it, without the coaches' notes, with the member's
// score when they noted one.
func WorkoutOf(ctx context.Context, w models.Workout, memberID int64) (Workout, error) {
	list, err := Workouts(ctx, []models.Workout{w}, memberID)
	if err != nil {
		return Workout{}, err
	}
	return list[0], nil
}

// Workouts presents sessions as WorkoutOf does, finding what the member may score and their scores
// in a few queries whatever the number of sessions.
func Workouts(ctx context.Context, workouts []models.Workout, memberID int64) ([]Workout, error) {
	out := make([]Workout, len(workouts))
	scored := []int64{}
	from, to := date.Date{}, date.Date{}
	for i, w := range workouts {
		blocks := w.Blocks.V
		if blocks == nil {
			blocks = []models.WorkoutBlock{}
		}
		out[i] = Workout{ID: w.ID, Date: w.Date, Title: w.Title, Type: ClassTypeOf(w.ClassType), ClassID: w.ClassID,
			Blocks: blocks, ScoreType: w.ScoreType}
		if w.ScoreType == nil {
			continue
		}
		scored = append(scored, w.ID)
		if len(scored) == 1 || w.Date.Before(from) {
			from = w.Date
		}
		if len(scored) == 1 || w.Date.After(to) {
			to = w.Date
		}
	}
	if len(scored) == 0 {
		return out, nil
	}
	scoreable, err := actions.ScoreableWorkouts(ctx, memberID, from, to)
	if err != nil {
		return nil, err
	}
	scores, err := model.Query[models.Performance]().WhereIn("workout_id", scored).WhereEq("user_id", memberID).Get(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		for _, s := range scoreable {
			out[i].CanScore = out[i].CanScore || s.ID == out[i].ID
		}
		for _, p := range scores {
			if p.WorkoutID != nil && *p.WorkoutID == out[i].ID && out[i].MyScore == nil {
				score := PerformanceOf(p)
				out[i].MyScore = &score
			}
		}
	}
	return out, nil
}

// Period is the days a list covers, from..to included: by default from fallbackFrom for
// fallbackDays, and never longer than maxDays.
type Period struct {
	From *date.Date `json:"from"`
	To   *date.Date `json:"to"`
}

func (p Period) Days(fallbackFrom date.Date, fallbackDays, maxDays int) (from, to date.Date, refused *web.Response) {
	from, to = fallbackFrom, fallbackFrom.AddDays(fallbackDays-1)
	if p.From != nil {
		from = *p.From
		if p.To == nil {
			to = from.AddDays(fallbackDays - 1)
		}
	}
	if p.To != nil {
		to = *p.To
	}
	if to.Before(from) {
		return from, to, web.Invalid("to", "La fin de la période précède son début.")
	}
	if from.DaysUntil(to) >= maxDays {
		return from, to, web.Invalid("to", "La période est trop longue.")
	}
	return from, to, nil
}

// Profile is the member's own account, without what the desk keeps on it.
type Profile struct {
	ID                      int64      `json:"id"`
	FirstName               string     `json:"first_name"`
	LastName                string     `json:"last_name"`
	Email                   string     `json:"email"`
	Phone                   string     `json:"phone"`
	Birthdate               *date.Date `json:"birthdate"`
	Address                 string     `json:"address"`
	Zip                     string     `json:"zip"`
	City                    string     `json:"city"`
	EmergencyContact        string     `json:"emergency_contact"`
	MedicalCertificateUntil *date.Date `json:"medical_certificate_until"`
	PhotoTagsRefused        bool       `json:"photo_tags_refused"`
}

func ProfileOf(u models.User) Profile {
	return Profile{ID: u.ID, FirstName: u.FirstName, LastName: u.LastName, Email: u.Email, Phone: u.Phone,
		Birthdate: u.Birthdate, Address: u.Address, Zip: u.Zip, City: u.City, EmergencyContact: u.EmergencyContact,
		MedicalCertificateUntil: u.MedicalCertificateUntil, PhotoTagsRefused: u.PhotoTagsRefused}
}

type Exercise struct {
	ID        int64            `json:"id"`
	Name      string           `json:"name"`
	Category  string           `json:"category"`
	ScoreType models.ScoreType `json:"score_type"`
}

func ExerciseOf(e models.Exercise) Exercise {
	return Exercise{ID: e.ID, Name: e.Name, Category: e.Category, ScoreType: e.ScoreType}
}

type WorkoutRef struct {
	ID    int64     `json:"id"`
	Title string    `json:"title"`
	Date  date.Date `json:"date"`
}

type Performance struct {
	ID         int64            `json:"id"`
	ExerciseID *int64           `json:"exercise_id"`
	WorkoutID  *int64           `json:"workout_id"`
	Date       date.Date        `json:"date"`
	ScoreType  models.ScoreType `json:"score_type"`
	Value      int64            `json:"value"`
	Reps       int64            `json:"reps"`
	RX         bool             `json:"rx"`
	Note       string           `json:"note"`
	IsRecord   bool             `json:"is_record"`
	Exercise   *Exercise        `json:"exercise"`
	Workout    *WorkoutRef      `json:"workout"`
}

// PerformanceOf presents a result with the name of what it is a result of, when loaded.
func PerformanceOf(p models.Performance) Performance {
	out := Performance{ID: p.ID, ExerciseID: p.ExerciseID, WorkoutID: p.WorkoutID, Date: p.Date, ScoreType: p.ScoreType,
		Value: p.Value, Reps: p.Reps, RX: p.RX, Note: p.Note, IsRecord: p.IsRecord}
	if p.Exercise != nil {
		e := ExerciseOf(*p.Exercise)
		out.Exercise = &e
	}
	if p.Workout != nil {
		out.Workout = &WorkoutRef{ID: p.Workout.ID, Title: p.Workout.Title, Date: p.Workout.Date}
	}
	return out
}
