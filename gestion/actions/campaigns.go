package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

// Audience picks the members a hand-written email goes to...
type Audience struct {
	Segment string // active, inactive, past_due, offer, staff
	OfferID int64
}

func (a Audience) Members(ctx context.Context) ([]models.User, error) {
	q := model.Query[models.User]().WhereEq("status", "active")
	switch a.Segment {
	case "staff":
		return q.Scope(models.ActiveStaff).Get(ctx)
	case "past_due":
		q = q.WhereRaw(`id in (select user_id from subscriptions where status = 'past_due')`)
	case "offer":
		q = q.WhereRaw(`id in (select user_id from subscriptions where offer_id = ? and status in ('active','paused','past_due'))`, a.OfferID)
	case "inactive":
		q = q.WhereRaw(`id in (select user_id from subscriptions where status = 'active') and not exists (
			select 1 from bookings b join classes c on c.id = b.class_id
			where b.user_id = users.id and b.status = 'booked' and c.starts_at between now() - interval '14 days' and now())`)
	default:
		q = q.WhereRaw(`id in (select user_id from subscriptions where status in ('active','paused','past_due'))`)
	}
	return q.WhereEq("role", models.Member).Get(ctx)
}

// SendCampaign queues the same message to everyone in the audience...
func SendCampaign(ctx context.Context, audience Audience, subject, message string) (int, error) {
	tpl, err := templateFor(ctx, "message")
	if err != nil {
		return 0, err
	}
	if !tpl.Enabled {
		return 0, templateOff("message")
	}
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	members, err := audience.Members(ctx)
	if err != nil {
		return 0, err
	}
	vars := map[string]string{"sujet": subject, "message": message}
	for _, m := range members {
		if m.Email == "" {
			continue
		}
		if err := queueEmail(ctx, box, tpl, &m.ID, m.Email, m.FirstName, vars); err != nil {
			return 0, err
		}
	}
	return len(members), nil
}
