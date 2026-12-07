package jobs

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

var All = []any{
	actions.SendEmailJob{},
	GenerateClasses{},
	ExpireSubscriptions{},
	BillMemberships{},
	RunReminders{},
	BroadcastFeedPost{},
}

// GenerateClasses keeps the planning filled from the weekly template a few weeks ahead...
type GenerateClasses struct {
	Weeks int
}

func (j GenerateClasses) Handle(ctx context.Context) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	_, err = actions.GenerateClasses(ctx, date.Today(ctx), max(j.Weeks, box.PlanningWeeksAhead()))
	return err
}

type ExpireSubscriptions struct{}

func (ExpireSubscriptions) Handle(ctx context.Context) error {
	return actions.ExpireSubscriptions(ctx)
}

type BillMemberships struct{}

func (BillMemberships) Handle(ctx context.Context) error {
	_, err := actions.BillMemberships(ctx)
	return err
}

type RunReminders struct{}

func (RunReminders) Handle(ctx context.Context) error {
	return actions.RunAllReminders(ctx)
}

// BroadcastFeedPost emails a news post to every active member...
type BroadcastFeedPost struct {
	PostID int64
}

func (BroadcastFeedPost) JobOptions() queue.Options {
	return queue.Options{Queue: "emails"}
}

func (j BroadcastFeedPost) Handle(ctx context.Context) error {
	post, err := model.Find[models.FeedPost](ctx, j.PostID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	members := model.Query[models.User]().Scope(models.Members).WhereEq("status", "active")
	for batch, err := range members.ChunkByID(ctx, 200) {
		if err != nil {
			return err
		}
		for _, member := range batch {
			if err := actions.Notify(ctx, "new_feed_post", member, map[string]string{"titre": post.Title, "texte": post.Body}); err != nil {
				return err
			}
		}
	}
	return nil
}
