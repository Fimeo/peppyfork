package seeders

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// demoProspects fills the pipeline: the demo's trials, people met at the desk or on social
// networks, a few lost and a few who subscribed...
func demoProspects(ctx context.Context, desk, owner models.User, today date.Date, now time.Time) error {
	trials, err := model.Query[models.Booking]().With("class", "user").WhereEq("kind", "trial").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	sources := []string{models.SourceForm, models.SourceForm, models.SourceSocial, models.SourceReferral, models.SourceDesk}
	goals := []string{"Reprendre le sport après une pause", "Préparer un Hyrox", "Perdre quelques kilos", "Gagner en force", ""}
	var prospects []models.Prospect
	for i, b := range trials {
		if b.User == nil || b.Class == nil {
			continue
		}
		p := models.Prospect{FirstName: b.User.FirstName, LastName: b.User.LastName, Email: b.User.Email, Phone: b.User.Phone,
			Level: []string{"beginner", "active", "crossfit"}[i%3], Goal: goals[i%len(goals)], Source: sources[i%len(sources)],
			Status: models.ProspectTrialBooked, UserID: &b.User.ID, BookingID: &b.ID, AssignedToID: &desk.ID,
			CreatedAt: b.Class.StartsAt.AddDate(0, 0, -3), UpdatedAt: b.Class.StartsAt.AddDate(0, 0, -3)}
		if p.Source == models.SourceForm {
			p.ConsentAt = &p.CreatedAt
		}
		if b.Class.StartsAt.Before(now) {
			p.Status = models.ProspectTrialDone
			p.NextFollowUp = new(date.Of(b.Class.StartsAt).AddDays(2))
			if i%4 == 3 {
				p.Status, p.LostReason, p.NextFollowUp = models.ProspectLost, "Trouve les formules trop chères", nil
			}
		}
		prospects = append(prospects, p)
	}

	subscribed, err := model.Query[models.User]().Scope(models.Members).
		WhereRaw("exists (select 1 from subscriptions s where s.user_id = users.id)").OrderBy("id").Limit(3).Get(ctx)
	if err != nil {
		return err
	}
	for i, m := range subscribed {
		converted := now.AddDate(0, 0, -7*(i+1))
		prospects = append(prospects, models.Prospect{FirstName: m.FirstName, LastName: m.LastName, Email: m.Email, Phone: m.Phone,
			Level: "beginner", Source: sources[i], Status: models.ProspectConverted, UserID: &m.ID, ConvertedAt: &converted,
			AssignedToID: &desk.ID, CreatedAt: converted.AddDate(0, 0, -10), UpdatedAt: converted})
	}

	consent := now.Add(-2 * time.Hour)
	prospects = append(prospects,
		models.Prospect{FirstName: "Margot", LastName: "Lemaire", Email: "margot.lemaire@exemple.fr", Phone: "06 41 22 87 10",
			Level: "active", Goal: "Je cours deux fois par semaine, je veux me renforcer", Source: models.SourceForm,
			Status: models.ProspectNew, ConsentAt: &consent, NextFollowUp: &today, CreatedAt: consent, UpdatedAt: consent},
		models.Prospect{FirstName: "Bastien", LastName: "Royer", Email: "bastien.royer@exemple.fr", Phone: "07 63 18 45 02",
			Level: "crossfit", Goal: "Ancien adhérent d'une box à Paris", Source: models.SourceSocial, Status: models.ProspectContacted,
			Notes: "A écrit sur Instagram. Rappelé lundi : dispo le soir seulement.", NextFollowUp: new(today.AddDays(1)),
			AssignedToID: &owner.ID, CreatedAt: now.AddDate(0, 0, -4), UpdatedAt: now.AddDate(0, 0, -1)},
		models.Prospect{FirstName: "Chloé", LastName: "Marchand", Phone: "06 72 90 11 54", Source: models.SourceReferral,
			Status: models.ProspectNew, Notes: "Amie de Léa, viendra avec elle.", NextFollowUp: new(today.AddDays(-1)),
			AssignedToID: &desk.ID, CreatedAt: now.AddDate(0, 0, -2), UpdatedAt: now.AddDate(0, 0, -2)},
		models.Prospect{FirstName: "Yacine", LastName: "Ferrand", Email: "yacine.ferrand@exemple.fr", Phone: "06 30 55 76 19",
			Level: "beginner", Source: models.SourceDesk, Status: models.ProspectLost, LostReason: "Déménage à Grenoble",
			CreatedAt: now.AddDate(0, 0, -20), UpdatedAt: now.AddDate(0, 0, -12)},
	)
	return model.CreateMany(ctx, prospects)
}
