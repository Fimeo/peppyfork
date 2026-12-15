package jobs

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/features"
	"app/models"
	"app/tenancy"
)

// The scheduled jobs run without a box: their Handle does each box's work in turn (tenancy.Each).
// Dispatched from a request, a job runs for the request's box.
var All = []any{
	actions.SendEmailJob{},
	GenerateClasses{},
	ExpireSubscriptions{},
	BillMemberships{},
	DebitDuePayments{},
	RunReminders{},
	BroadcastFeedPost{},
	MarkMissedClasses{},
	CreateFollowUpTasks{},
	FollowUpFailedPayments{},
	IssueMissingInvoices{},
	PurgePersonalData{},
}

// FollowUpFailedPayments sends the follow-up emails of the refused payments, step by step...
type FollowUpFailedPayments struct{}

func (j FollowUpFailedPayments) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j FollowUpFailedPayments) handle(ctx context.Context) error {
	sent, err := actions.RunDunning(ctx)
	slog.InfoContext(ctx, "Refused payments followed up.", "sent", sent)
	return err
}

// IssueMissingInvoices invoices the recently paid payments that slipped through without one...
type IssueMissingInvoices struct{}

func (j IssueMissingInvoices) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j IssueMissingInvoices) handle(ctx context.Context) error {
	issued, err := actions.IssueMissingInvoices(ctx)
	slog.InfoContext(ctx, "Missing invoices issued.", "issued", issued)
	return err
}

// GenerateClasses keeps the planning filled from the weekly template a few weeks ahead...
type GenerateClasses struct {
	Weeks int
}

func (j GenerateClasses) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j GenerateClasses) handle(ctx context.Context) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	weeks := max(j.Weeks, box.PlanningWeeksAhead())
	created, err := actions.GenerateClasses(ctx, date.TodayIn(ctx, box.Location()), weeks)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Classes generated from the weekly template.", "created", created, "weeks", weeks)
	return nil
}

type ExpireSubscriptions struct{}

func (j ExpireSubscriptions) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j ExpireSubscriptions) handle(ctx context.Context) error {
	return actions.ExpireSubscriptions(ctx)
}

type BillMemberships struct{}

func (j BillMemberships) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j BillMemberships) handle(ctx context.Context) error {
	created, err := actions.BillMemberships(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Monthly payments created.", "created", created)
	return nil
}

// PurgePersonalData forgets what the box keeps only for a while (actions.PurgePersonalData).
type PurgePersonalData struct{}

func (j PurgePersonalData) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j PurgePersonalData) handle(ctx context.Context) error {
	purged, err := actions.PurgePersonalData(ctx)
	slog.InfoContext(ctx, "Personal data past its retention purged.", "rows", purged)
	return err
}

type DebitDuePayments struct{}

func (j DebitDuePayments) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j DebitDuePayments) handle(ctx context.Context) error {
	asked, err := actions.DebitDuePayments(ctx)
	slog.InfoContext(ctx, "SEPA debits asked to the payment provider.", "asked", asked)
	return err
}

type RunReminders struct{}

func (j RunReminders) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j RunReminders) handle(ctx context.Context) error {
	return actions.RunAllReminders(ctx)
}

// BroadcastFeedPost emails a news post to the members of its audience...
type BroadcastFeedPost struct {
	PostID int64
}

func (BroadcastFeedPost) JobOptions() queue.Options {
	return queue.Options{Queue: "emails"}
}

func (j BroadcastFeedPost) Handle(ctx context.Context) error {
	if on, err := features.On(ctx, features.Feed); err != nil || !on {
		return err
	}
	post, err := model.Find[models.FeedPost](ctx, j.PostID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	// Claiming the post first keeps a second run, or a post published again, from emailing it twice,
	// and a post unpublished while the broadcast waited is not sent at all...
	claimed, err := model.Query[models.FeedPost]().WhereEq("id", post.ID).WhereEq("published", true).
		WhereEq("notify_members", true).WhereNull("notified_at").Update(ctx, db.Values{"notified_at": date.Now(ctx)})
	if err != nil || claimed == 0 {
		return err
	}
	sent := 0
	members := model.Query[models.User]().Scope(models.AudienceOf(post.ID))
	for batch, err := range members.ChunkByID(ctx, 200) {
		if err != nil {
			return err
		}
		for _, member := range batch {
			if err := actions.Notify(ctx, "new_feed_post", member, map[string]string{"titre": post.Title, "texte": post.Body}); err != nil {
				return err
			}
			sent++
		}
	}
	slog.InfoContext(ctx, "Feed post broadcast.", "post_id", post.ID, "members", sent)
	return nil
}

// MarkMissedClasses marks absent the members who never checked in to a class that ended...
type MarkMissedClasses struct{}

func (j MarkMissedClasses) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j MarkMissedClasses) handle(ctx context.Context) error {
	marked, err := actions.MarkMissedClasses(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Members who did not check in marked absent.", "marked", marked)
	return nil
}

// CreateFollowUpTasks adds the team's follow-ups: members who stopped coming, formulas ending...
type CreateFollowUpTasks struct{}

func (j CreateFollowUpTasks) Handle(ctx context.Context) error {
	return tenancy.Each(ctx, j.handle)
}

func (j CreateFollowUpTasks) handle(ctx context.Context) error {
	created, err := actions.CreateFollowUpTasks(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Follow-up tasks created.", "created", created)
	return nil
}
