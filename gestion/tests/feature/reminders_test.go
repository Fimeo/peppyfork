package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func TestTheInactivityReminderEmailsAbsentMembersOnce(t *testing.T) {
	client, _ := newBox(t)
	absent := client.Create(factories.Subscription)
	rule := models.ReminderRule{Name: "Absent 14 jours", Kind: models.Inactive, Days: 14, CooldownDays: 30,
		TemplateKey: "reminder_inactive", Active: true}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	sent, err := actions.RunReminder(client.Context(), rule)
	if err != nil {
		t.Fatal(err)
	}
	if sent != 1 {
		t.Fatalf("sent %d reminders, want 1", sent)
	}
	client.AssertDatabaseHas("reminder_logs", db.Values{"reminder_rule_id": rule.ID, "user_id": absent.UserID})
	client.AssertDatabaseHas("sent_emails", db.Values{"user_id": absent.UserID, "template_key": "reminder_inactive"})

	again, err := actions.RunReminder(client.Context(), rule)
	if err != nil {
		t.Fatal(err)
	}
	if again != 0 {
		t.Errorf("the cooldown let %d reminders through", again)
	}
}
