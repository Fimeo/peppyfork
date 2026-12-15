package seeders

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// followup gives the demo box what the team follows of its members: notes on their files (an
// injury pinned for the coaches), tasks to do, and the absences of the last weeks, with bookings
// suspended after three in a month...
func followup(ctx context.Context) error {
	if n, err := model.Query[models.MemberNote]().Count(ctx); err != nil || n > 0 {
		return err
	}
	staff, err := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("id").Get(ctx)
	if err != nil || len(staff) < 3 {
		return err
	}
	members, err := model.Query[models.User]().Scope(models.Members).WhereEq("status", "active").OrderBy("id").Limit(12).Get(ctx)
	if err != nil || len(members) < 6 {
		return err
	}
	owner, desk, coach := staff[0], staff[1], staff[2]
	now := date.Now(ctx)
	today := date.Today(ctx)

	if _, err := db.Table("box_settings").WhereEq("id", boxID(ctx)).Update(ctx, db.Values{
		"no_show_ban_after": 3, "no_show_ban_window_days": 30, "no_show_ban_days": 7,
	}); err != nil {
		return err
	}
	if err := models.ForgetBox(ctx); err != nil {
		return err
	}

	ago := func(days int) time.Time { return now.AddDate(0, 0, -days) }
	notes := []models.MemberNote{
		{MemberID: members[0].ID, AuthorID: &coach.ID, Pinned: true, Visibility: models.NoteForTeam, CreatedAt: ago(5), UpdatedAt: ago(5),
			Body: "Douleur à l'épaule droite : pas de kipping ni de snatch lourd jusqu'à nouvel ordre. Adapter avec des strict pull-ups."},
		{MemberID: members[0].ID, AuthorID: &desk.ID, Visibility: models.NoteForTeam, CreatedAt: ago(20), UpdatedAt: ago(20),
			Body: "Objectif : premier muscle-up avant l'été. Intéressée par le cours de gym du vendredi."},
		{MemberID: members[1].ID, AuthorID: &owner.ID, Visibility: models.NoteForManagers, CreatedAt: ago(9), UpdatedAt: ago(9),
			Body: "Situation financière compliquée en ce moment : on a convenu d'étaler l'impayé de novembre sur deux mois."},
		{MemberID: members[2].ID, AuthorID: &coach.ID, Pinned: true, Visibility: models.NoteForTeam, CreatedAt: ago(2), UpdatedAt: ago(2),
			Body: "Enceinte (2e trimestre) : éviter les sauts, le travail allongé sur le dos et les charges maximales."},
		{MemberID: members[3].ID, AuthorID: &desk.ID, Visibility: models.NoteForTeam, CreatedAt: ago(14), UpdatedAt: ago(14),
			Body: "Prépare l'Hyrox de mars : lui proposer le créneau du dimanche."},
	}
	if err := model.CreateMany(ctx, notes); err != nil {
		return err
	}

	due := func(days int) *date.Date { d := today.AddDays(days); return &d }
	tasks := []models.Task{
		{Title: "Rappeler " + members[4].Name() + " pour son certificat médical", Description: "Le certificat a expiré, lui demander de le déposer à l'accueil.",
			DueOn: due(0), AssigneeID: &desk.ID, MemberID: &members[4].ID, CreatedByID: &owner.ID, Status: models.TaskTodo},
		{Title: "Commander des bandes de kinésiologie", DueOn: due(-2), AssigneeID: &desk.ID, CreatedByID: &coach.ID, Status: models.TaskTodo},
		{Title: "Faire le point technique avec " + members[0].Name(), Description: "Revoir le programme d'épaule avec elle après le cours de jeudi.",
			DueOn: due(3), AssigneeID: &coach.ID, MemberID: &members[0].ID, CreatedByID: &coach.ID, Status: models.TaskTodo},
		{Title: "Préparer les feuilles de score de la compétition interne", DueOn: due(10), AssigneeID: &owner.ID, CreatedByID: &owner.ID, Status: models.TaskTodo},
		{Title: "Vérifier l'extincteur de la salle", DueOn: due(-6), AssigneeID: &owner.ID, CreatedByID: &desk.ID, Status: models.TaskDone,
			DoneAt: new(ago(5)), DoneByID: &owner.ID},
	}
	if err := model.CreateMany(ctx, tasks); err != nil {
		return err
	}

	// The absences of the last month count; three of them suspend the member's bookings...
	absent, err := model.Query[models.Booking]().WhereEq("status", models.Booked).WhereEq("kind", "member").WhereEq("attendance", "absent").
		WhereRaw("class_id in (select id from classes where starts_at > ? and starts_at < ?)", ago(30), now).With("class").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	var noShows []models.NoShow
	for _, b := range absent {
		if b.UserID == nil || b.Class == nil {
			continue
		}
		noShows = append(noShows, models.NoShow{BookingID: b.ID, UserID: *b.UserID, ClassID: b.ClassID, OccurredAt: b.Class.StartsAt,
			Source: models.NoShowByStaff, SessionUsed: true, CreatedAt: b.Class.EndsAt, UpdatedAt: b.Class.EndsAt})
	}
	if len(noShows) == 0 {
		return nil
	}
	return model.CreateMany(ctx, noShows)
}
