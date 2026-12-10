package actions

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/features"
	"app/models"
)

// Target is a member a reminder rule picks, with the values its email needs...
type Target struct {
	User   models.User       `json:"user"`
	Reason string            `json:"reason"`
	Vars   map[string]string `json:"-"`
}

type memberActivity struct {
	UserID    int64      `json:"user_id"`
	LastVisit *time.Time `json:"last_visit"`
	Recent    int64      `json:"recent"`
	Before    int64      `json:"before"`
	TrialAt   *time.Time `json:"trial_at"`
}

// Targets lists the members a rule would remind today, leaving out those it reminded within its cooldown...
func Targets(ctx context.Context, rule models.ReminderRule) ([]Target, error) {
	now := date.Now(ctx)
	today, err := boxToday(ctx)
	if err != nil {
		return nil, err
	}
	var targets []Target

	activeMembers := `select distinct u.id from users u join subscriptions s on s.user_id = u.id
		where u.role = 'member' and u.status = 'active' and s.status in ('active','past_due')`

	switch rule.Kind {
	case models.Inactive:
		rows, err := db.Select[memberActivity](ctx, `
			select a.id as user_id, max(c.starts_at) as last_visit, 0 as recent, 0 as before, null as trial_at
			from (`+activeMembers+`) a
			left join bookings b on b.user_id = a.id and b.status = 'booked' and coalesce(b.attendance,'present') = 'present'
			left join classes c on c.id = b.class_id and c.starts_at < ?
			group by a.id
			having coalesce(max(c.starts_at), '-infinity') < ?`, now, now.AddDate(0, 0, -int(rule.Days)))
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			days := "plus de " + strconv.FormatInt(rule.Days, 10)
			reason := "Jamais venu"
			if row.LastVisit != nil {
				d := int(now.Sub(*row.LastVisit).Hours() / 24)
				days = strconv.Itoa(d)
				reason = "Dernière séance il y a " + days + " jours"
			}
			targets = append(targets, Target{User: models.User{ID: row.UserID}, Reason: reason, Vars: map[string]string{"jours": days}})
		}

	case models.FrequencyDrop:
		rows, err := db.Select[memberActivity](ctx, `
			select a.id as user_id, null as last_visit,
				count(*) filter (where c.starts_at >= ?) as recent,
				count(*) filter (where c.starts_at < ? and c.starts_at >= ?) as before,
				null as trial_at
			from (`+activeMembers+`) a
			join bookings b on b.user_id = a.id and b.status = 'booked' and coalesce(b.attendance,'present') = 'present'
			join classes c on c.id = b.class_id and c.starts_at < ?
			group by a.id`, now.AddDate(0, 0, -28), now.AddDate(0, 0, -28), now.AddDate(0, 0, -84), now)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			average := float64(row.Before) / 2 // 8 weeks before, compared with the last 4...
			if average < 2 || float64(row.Recent) > average*(1-float64(rule.DropPercent)/100) {
				continue
			}
			targets = append(targets, Target{
				User:   models.User{ID: row.UserID},
				Reason: strconv.FormatInt(row.Recent, 10) + " séances sur 4 semaines (moyenne " + strconv.FormatFloat(average, 'f', 0, 64) + ")",
				Vars:   map[string]string{"recent": strconv.FormatInt(row.Recent, 10), "avant": strconv.FormatFloat(average, 'f', 0, 64)},
			})
		}

	case models.Expiring:
		subs, err := model.Query[models.Subscription]().With("offer").
			WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue}).
			WhereGroup(func(q *model.Builder[models.Subscription]) *model.Builder[models.Subscription] {
				return q.WhereBetween("end_date", today, today.AddDays(int(rule.Days))).OrWhereLe("sessions_left", 1)
			}).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, s := range subs {
			end := "bientôt"
			reason := "Plus qu'une séance"
			if s.EndDate != nil {
				end = FrenchDate(s.EndDate.In(timeZone(ctx)))
				reason = "Se termine le " + end
			}
			targets = append(targets, Target{User: models.User{ID: s.UserID}, Reason: s.Offer.Name + " · " + reason,
				Vars: map[string]string{"formule": s.Offer.Name, "fin": end}})
		}

	case models.TrialFollowup:
		rows, err := db.Select[memberActivity](ctx, `
			select b.user_id, null as last_visit, 0 as recent, 0 as before, max(c.starts_at) as trial_at
			from bookings b join classes c on c.id = b.class_id
			where b.kind = 'trial' and b.user_id is not null and b.status = 'booked'
				and c.starts_at between ? and ?
				and not exists (select 1 from subscriptions s join offers o on o.id = s.offer_id
					where s.user_id = b.user_id and o.kind = 'membership' and s.status in ('active','pending'))
			group by b.user_id`, now.AddDate(0, 0, -int(rule.Days)-1), now.AddDate(0, 0, -int(rule.Days)))
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			targets = append(targets, Target{User: models.User{ID: row.UserID}, Reason: "Essai il y a " + strconv.FormatInt(rule.Days, 10) + " jours"})
		}

	case models.BirthdayGreets:
		ids, err := db.Select[int64](ctx, `select id from users where role = 'member' and status = 'active' and birthdate is not null
			and extract(month from birthdate) = ? and extract(day from birthdate) = ?`, int(today.In(timeZone(ctx)).Month()), today.In(timeZone(ctx)).Day())
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			targets = append(targets, Target{User: models.User{ID: id}, Reason: "Anniversaire aujourd'hui"})
		}
	}

	return withMembers(ctx, rule, targets)
}

// withMembers loads each target's account and drops those reminded within the rule's cooldown...
func withMembers(ctx context.Context, rule models.ReminderRule, targets []Target) ([]Target, error) {
	if len(targets) == 0 {
		return targets, nil
	}
	ids := make([]int64, len(targets))
	for i, t := range targets {
		ids[i] = t.User.ID
	}
	// Without a cooldown a rule would still remind a member at most once a day, however often it runs...
	cooldown := max(rule.CooldownDays, 1)
	recent, err := db.Table("reminder_logs").WhereEq("reminder_rule_id", rule.ID).WhereIn("user_id", ids).
		WhereGt("created_at", date.Now(ctx).AddDate(0, 0, -int(cooldown))).Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}
	skip := map[int64]bool{}
	for _, id := range recent {
		skip[id] = true
	}
	users, err := model.Query[models.User]().WhereIn("id", ids).WhereEq("status", "active").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.User{}
	for _, u := range users {
		byID[u.ID] = u
	}
	out := targets[:0]
	seen := map[int64]bool{}
	for _, t := range targets {
		u, ok := byID[t.User.ID]
		if !ok || skip[u.ID] || seen[u.ID] {
			continue
		}
		seen[u.ID] = true
		t.User = u
		out = append(out, t)
	}
	return out, nil
}

// RunReminder emails every target of the rule and remembers it for the cooldown...
func RunReminder(ctx context.Context, rule models.ReminderRule) (int, error) {
	targets, err := Targets(ctx, rule)
	if err != nil {
		return 0, err
	}
	for _, t := range targets {
		if err := Notify(ctx, rule.TemplateKey, t.User, t.Vars); err != nil {
			return 0, err
		}
		if err := model.Create(ctx, &models.ReminderLog{ReminderRuleID: rule.ID, UserID: t.User.ID}); err != nil {
			return 0, err
		}
	}
	if err := model.Update(ctx, &rule, db.Values{"last_run_at": date.Now(ctx)}); err != nil {
		return 0, err
	}
	return len(targets), nil
}

func RunAllReminders(ctx context.Context) error {
	if on, err := features.On(ctx, features.Reminders); err != nil || !on {
		return err
	}
	rules, err := model.Query[models.ReminderRule]().WhereEq("active", true).Get(ctx)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		sent, err := RunReminder(ctx, rule)
		if err != nil {
			return err
		}
		slog.InfoContext(ctx, "Reminder rule run.", "reminder_rule_id", rule.ID, "kind", rule.Kind, "sent", sent)
	}
	return nil
}
