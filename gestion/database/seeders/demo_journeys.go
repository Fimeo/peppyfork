package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// journeys fills in what the guided tours of the FAQ walk through and the rest of the demo leaves
// out: members who checked in by themselves, late cancellations, a formula on pause, the emails a
// member received, the phones signed in to the app, the history of the team's changes and an
// archived member whose data can be exported or erased.
func journeys(ctx context.Context) error {
	if n, err := model.Query[models.APIToken]().Count(ctx); err != nil || n > 0 {
		return err
	}
	lea, err := model.Query[models.User]().WhereEq("email", "adherent@demo.fr").First(ctx)
	if err != nil {
		return err
	}
	staff, err := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("id").Get(ctx)
	if err != nil || len(staff) < 3 {
		return err
	}
	owner, desk := staff[0], staff[1]
	now := date.Now(ctx)
	today := date.Today(ctx)
	ago := func(days int) time.Time { return now.AddDate(0, 0, -days) }

	// Most members who came to a class in the last two weeks checked in by themselves.
	if _, err := db.Exec(ctx, `update bookings b set checked_in_at = c.starts_at - interval '5 minutes',
			checkin_method = case when b.id % 3 = 0 then ? when b.id % 3 = 1 then ? else ? end
		from classes c where c.id = b.class_id and b.status = 'booked' and b.user_id is not null
			and b.attendance is distinct from 'absent' and c.starts_at between ? and ?`,
		actions.CheckinQR, actions.CheckinGeo, actions.CheckinDesk, ago(14), now); err != nil {
		return err
	}

	// A few cancellations came too late and counted a session.
	if _, err := db.Exec(ctx, `update bookings set status = 'late_cancel', cancelled_at = (select starts_at from classes where id = class_id) - interval '2 hours'
		where id in (select b.id from bookings b join classes c on c.id = b.class_id
			where b.status = 'booked' and b.kind = 'member' and b.user_id <> ? and c.starts_at between ? and ? order by b.id limit 4)`,
		lea.ID, ago(20), ago(2)); err != nil {
		return err
	}

	// A member injured for three weeks put their formula on pause.
	paused, err := model.Query[models.Subscription]().WhereEq("status", models.Active).WhereNe("user_id", lea.ID).
		WhereNotNull("end_date").OrderBy("id").First(ctx)
	if err == nil {
		from, until := today.AddDays(-3), today.AddDays(18)
		if err := model.Update(ctx, &paused, db.Values{"status": models.Paused, "paused_from": from, "paused_until": until,
			"end_date": paused.EndDate.AddDays(from.DaysUntil(until) + 1)}); err != nil {
			return err
		}
	}

	// What Léa received from the box.
	sent := func(key, subject, body string, days int) models.SentEmail {
		at := ago(days)
		return models.SentEmail{UserID: &lea.ID, ToEmail: lea.Email, TemplateKey: key, Subject: subject, Body: body,
			Status: "sent", SentAt: &at, CreatedAt: at, UpdatedAt: at}
	}
	emails := []models.SentEmail{
		sent("welcome", "Bienvenue chez CrossFit Les Docks !", "Salut Léa,\n\nTon compte est prêt : réserve tes cours depuis ton espace.", 60),
		sent("booking_confirmed", "Réservation confirmée : CrossFit", "Salut Léa,\n\nTa place est réservée. À bientôt à la box !", 6),
		sent("waitlist_promoted", "Une place s'est libérée !", "Salut Léa,\n\nTu passes de la liste d'attente au cours : ta place est réservée.", 3),
		sent("message", "Compétition interne samedi", "Salut Léa,\n\nInscris-toi à l'accueil pour la compétition interne de samedi !", 1),
	}
	if err := model.CreateMany(ctx, emails); err != nil {
		return err
	}

	// Léa uses the app on her phone and on a tablet.
	tokens := []models.APIToken{
		{UserID: lea.ID, Name: "iPhone de Léa", TokenHash: "demo-iphone", LastUsedAt: new(ago(0)), CreatedAt: ago(40), UpdatedAt: ago(0)},
		{UserID: lea.ID, Name: "iPad", TokenHash: "demo-ipad", LastUsedAt: new(ago(12)), CreatedAt: ago(30), UpdatedAt: ago(12)},
	}
	if err := model.CreateMany(ctx, tokens); err != nil {
		return err
	}

	// A former member, archived, whose data the box can hand over or erase.
	former, err := model.Query[models.User]().Scope(models.Members).WhereEq("status", "active").
		WhereRaw("id not in (select user_id from subscriptions where status in ('active', 'paused', 'past_due', 'pending'))").
		WhereNe("id", lea.ID).OrderBy("id").First(ctx)
	if err == nil {
		if err := model.Update(ctx, &former, db.Values{"status": "archived"}); err != nil {
			return err
		}
	}

	// The history of the team's changes, as the listeners record them outside the seeders.
	entry := func(actor models.User, action, entity string, id int64, summary string, days int) models.AuditLog {
		return models.AuditLog{ActorID: &actor.ID, Action: action, EntityType: entity, EntityID: &id, Summary: summary,
			CreatedAt: ago(days), UpdatedAt: ago(days)}
	}
	logs := []models.AuditLog{
		entry(desk, "created", "member", lea.ID, lea.Name(), 60),
		entry(desk, "updated", "member", lea.ID, lea.Name(), 20),
		entry(owner, "updated", "box", 1, "Réglages de la box", 8),
	}
	if former.ID != 0 {
		logs = append(logs, entry(desk, "updated", "member", former.ID, fmt.Sprintf("%s archivé(e)", former.Name()), 4))
	}
	return model.CreateMany(ctx, logs)
}
