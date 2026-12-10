package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

const (
	// InactiveTaskDays is how long a subscribed member may stay away before the team calls them...
	InactiveTaskDays = 14
	// ExpiringTaskDays is how long before a formula ends, with nothing to follow it, the team offers a renewal...
	ExpiringTaskDays = 7
)

type inactiveMember struct {
	ID        int64      `db:"id"`
	FirstName string     `db:"first_name"`
	LastName  string     `db:"last_name"`
	LastVisit *time.Time `db:"last_visit"`
}

type endingSubscription struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	EndDate   date.Date `db:"end_date"`
	OfferName string    `db:"offer_name"`
	FirstName string    `db:"first_name"`
	LastName  string    `db:"last_name"`
}

// CreateFollowUpTasks gives the team the follow-ups worth a call: a subscribed member who stopped
// coming, a formula ending with no renewal. Each is created once, done or not: a member who comes
// back and stops again gets a new one...
func CreateFollowUpTasks(ctx context.Context) (int, error) {
	if on, err := features.On(ctx, features.Tasks); err != nil || !on {
		return 0, err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx)
	today := date.TodayIn(ctx, box.Location())
	since := now.AddDate(0, 0, -InactiveTaskDays)

	inactive, err := db.Select[inactiveMember](ctx, `select u.id, u.first_name, u.last_name, v.last_visit
		from users u
		left join lateral (
			select max(c.starts_at) as last_visit from bookings b join classes c on c.id = b.class_id
			where b.user_id = u.id and b.status = 'booked' and c.starts_at < ? and coalesce(b.attendance, 'present') = 'present'
		) v on true
		where u.role = 'member' and u.status = 'active'
			and exists (select 1 from subscriptions s where s.user_id = u.id and s.status = 'active' and s.start_date <= ?)
			and coalesce(v.last_visit, u.created_at) < ?
		order by u.id`, now, today.AddDays(-InactiveTaskDays), since)
	if err != nil {
		return 0, err
	}
	created := 0
	for _, m := range inactive {
		key, since := fmt.Sprintf("inactive:%d:never", m.ID), "ne vient pas depuis son inscription"
		if m.LastVisit != nil {
			key = fmt.Sprintf("inactive:%d:%s", m.ID, date.Of(m.LastVisit.In(box.Location())).Format("2006-01-02"))
			since = fmt.Sprintf("pas venu(e) depuis le %s", FrenchDate(m.LastVisit.In(box.Location())))
		}
		ok, err := createOnce(ctx, key, models.Task{MemberID: &m.ID, DueOn: &today,
			Title:       fmt.Sprintf("Prendre des nouvelles de %s %s", m.FirstName, m.LastName),
			Description: fmt.Sprintf("Abonné(e) actif(ve), %s. Un appel ou un message pour savoir si tout va bien.", since)})
		if err != nil {
			return created, err
		}
		if ok {
			created++
		}
	}

	ending, err := db.Select[endingSubscription](ctx, `select s.id, s.user_id, s.end_date, o.name as offer_name, u.first_name, u.last_name
		from subscriptions s join offers o on o.id = s.offer_id join users u on u.id = s.user_id
		where s.status in ('active','past_due') and s.end_date between ? and ? and u.status = 'active'
			and not exists (select 1 from subscriptions x where x.user_id = s.user_id and x.id <> s.id
				and x.status in ('active','past_due','paused','pending') and (x.end_date is null or x.end_date > s.end_date))
		order by s.id`, today, today.AddDays(ExpiringTaskDays))
	if err != nil {
		return created, err
	}
	for _, s := range ending {
		ok, err := createOnce(ctx, fmt.Sprintf("expiring:%d", s.ID), models.Task{MemberID: &s.UserID, DueOn: &today,
			Title: fmt.Sprintf("Proposer un renouvellement à %s %s", s.FirstName, s.LastName),
			Description: fmt.Sprintf("Sa formule %s se termine le %s, et rien n'est prévu ensuite.",
				s.OfferName, FrenchDate(s.EndDate.In(box.Location())))})
		if err != nil {
			return created, err
		}
		if ok {
			created++
		}
	}
	return created, nil
}

func createOnce(ctx context.Context, key string, task models.Task) (bool, error) {
	_, created, err := model.FirstOrCreate[models.Task](ctx, db.Values{"auto_key": key}, db.Values{
		"title": task.Title, "description": task.Description, "due_on": task.DueOn, "member_id": task.MemberID, "status": models.TaskTodo,
	})
	return created, err
}
