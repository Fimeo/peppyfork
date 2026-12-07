package reminderruns

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	rule, err := model.FromRoute[models.ReminderRule](r, "reminder")
	if err != nil {
		return web.Fail(err)
	}
	sent := 0
	err = actions.RequireTemplate(r, rule.TemplateKey)
	if err == nil {
		sent, err = actions.RunReminder(r, rule)
	}
	return support.Outcome(r, err, fmt.Sprintf("%d relance(s) envoyée(s)", sent))
}
