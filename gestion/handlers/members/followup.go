package members

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// addFollowUp puts on the member's file what the team follows of them: the notes me may read,
// their absences and what they cost, a suspension of their bookings, and the tasks about them.
func addFollowUp(ctx context.Context, props inertia.Props, member models.User, me *models.User) error {
	notes, err := model.Query[models.MemberNote]().With("author").Scope(models.NotesVisibleTo(me)).
		WhereEq("member_id", member.ID).OrderByDesc("pinned").OrderByDesc("created_at").Get(ctx)
	if err != nil {
		return err
	}
	for i := range notes {
		notes[i].Author = notes[i].Author.Card()
	}
	noShows, err := model.Query[models.NoShow]().With("class.class_type", "payment", "waived_by").
		WhereEq("user_id", member.ID).OrderByDesc("occurred_at").Limit(30).Get(ctx)
	if err != nil {
		return err
	}
	for i := range noShows {
		noShows[i].WaivedBy = noShows[i].WaivedBy.Card()
		if !me.IsAdmin() {
			noShows[i].Payment = nil
		}
	}
	bannedUntil, err := actions.BannedUntil(ctx, member.ID)
	if err != nil {
		return err
	}
	recent, err := actions.RecentNoShows(ctx, member.ID)
	if err != nil {
		return err
	}
	tasks, err := model.Query[models.Task]().With("assignee").WhereEq("member_id", member.ID).
		OrderBy("status").OrderByRaw("due_on asc nulls last").OrderByDesc("id").Limit(30).Get(ctx)
	if err != nil {
		return err
	}
	for i := range tasks {
		tasks[i].Assignee = tasks[i].Assignee.Card()
	}
	staff, err := model.Query[models.User]().Scope(models.ActiveStaff).OrderBy("first_name").Get(ctx)
	if err != nil {
		return err
	}
	cards := make([]*models.User, len(staff))
	for i := range staff {
		cards[i] = staff[i].Card()
	}
	props["notes"], props["noShows"], props["tasks"], props["staff"] = notes, noShows, tasks, cards
	props["penalties"] = map[string]any{"banned_until": bannedUntil, "recent": recent}
	return nil
}
