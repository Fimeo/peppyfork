package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tenancy"
)

// Record writes one line of the box's history, attributed to the signed-in user when there is one...
func Record(ctx context.Context, action, entityType string, entityID int64, summary string, changes map[string]models.Change) error {
	entry := models.AuditLog{
		Action:     action,
		EntityType: entityType,
		Summary:    summary,
	}
	if entityID != 0 {
		entry.EntityID = &entityID
	}
	if user := models.CurrentUser(ctx); user != nil {
		entry.ActorID = &user.ID
	}
	if len(changes) > 0 {
		entry.Changes = new(db.NewJSON(changes))
	}
	// A box's history is its own, the line of its creation too, written before anything acts for it.
	if _, ok := tenancy.ID(ctx); !ok && entityType == "box" {
		ctx = tenancy.With(ctx, entityID)
	}
	if err := model.Create(ctx, &entry); err != nil {
		return fmt.Errorf("audit: %w", err)
	}

	return nil
}
