package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tenancy"
)

// OpenBox creates a box with what every box needs, and its owner's account: the welcome email gives
// the owner a temporary password. The box answers at its slug's subdomain.
func OpenBox(ctx context.Context, box models.BoxSettings, owner models.User) (models.BoxSettings, models.User, error) {
	box.Slug = strings.ToLower(strings.TrimSpace(box.Slug))
	// The columns' defaults, which a struct's zero values would overwrite.
	if box.Timezone == "" {
		box.Timezone = "Europe/Paris"
	}
	if box.CheckinRadiusM == 0 {
		box.CheckinQR, box.CheckinRadiusM, box.CheckinOpensMinutes, box.CheckinClosesMinutes = true, 150, 30, 15
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if box.Slug != "" {
			taken, err := model.Query[models.BoxSettings]().WhereEq("slug", box.Slug).Exists(ctx)
			if err != nil {
				return err
			}
			if taken {
				return refuse("L'adresse %q est déjà prise par une autre box.", box.Slug)
			}
		}
		if err := model.Create(ctx, &box); err != nil {
			return err
		}
		ctx = tenancy.With(ctx, box.ID)
		if err := EnsureBoxEssentials(ctx); err != nil {
			return err
		}
		owner.Role = models.Owner
		owner.Email = strings.ToLower(strings.TrimSpace(owner.Email))
		var err error
		owner, err = CreateAccount(ctx, owner, true)
		return err
	})
	return box, owner, err
}

// EnsureBoxEssentials gives the box what it needs from its first day: its email templates, the
// exercise catalogue and workout library, and the usual reminder rules (switched on but one).
func EnsureBoxEssentials(ctx context.Context) error {
	if err := EnsureTemplates(ctx); err != nil {
		return err
	}
	if err := EnsureExercises(ctx); err != nil {
		return err
	}
	if err := EnsureWorkoutLibrary(ctx); err != nil {
		return err
	}
	count, err := model.Query[models.ReminderRule]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	rules := []models.ReminderRule{
		{Name: "Absent depuis 14 jours", Kind: models.Inactive, Days: 14, CooldownDays: 21, TemplateKey: "reminder_inactive", Active: true},
		{Name: "Fréquence divisée par deux", Kind: models.FrequencyDrop, Days: 28, DropPercent: 50, CooldownDays: 30, TemplateKey: "reminder_frequency", Active: true},
		{Name: "Abonnement qui se termine", Kind: models.Expiring, Days: 7, CooldownDays: 14, TemplateKey: "subscription_expiring", Active: true},
		{Name: "Suivi 2 jours après l'essai", Kind: models.TrialFollowup, Days: 2, CooldownDays: 365, TemplateKey: "trial_followup", Active: true},
		{Name: "Anniversaire", Kind: models.BirthdayGreets, Days: 0, CooldownDays: 300, TemplateKey: "birthday", Active: false},
	}
	return model.CreateMany(ctx, rules)
}
