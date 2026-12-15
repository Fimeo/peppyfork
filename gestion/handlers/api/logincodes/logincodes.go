// Package logincodes sends members a one-time code by email or text message, to sign in to the API
// without their password. The answer is the same whether the email has an account or not.
package logincodes

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/tenancy"
)

type Request struct {
	Email   string `json:"email" transform:"lowercase"`
	Channel string `json:"channel"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Channel, rule.Required, rule.In(models.CodeByEmail, models.CodeBySMS)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, tenancy.Key(r, "login-code:")+form.Email, rate.Per(3, 10*time.Minute), rate.PerMinute(1)); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, tenancy.Key(r, "login-code-ip:")+r.IP(), rate.PerHour(20)); err != nil {
		return web.Fail(err)
	}

	member, err := model.Query[models.User]().WhereEq("status", "active").WhereEq("role", models.Member).
		WhereEq("email", strings.ToLower(form.Email)).First(r)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return web.Fail(err)
	default:
		err := actions.SendLoginCode(r, member, form.Channel)
		if _, refused := errors.AsType[actions.Refusal](err); refused {
			// The refusal would tell a stranger that the email has an account.
			slog.WarnContext(r, "Login code refused.", "user_id", member.ID, "channel", form.Channel, "reason", err.Error())
		} else if err != nil {
			return web.Fail(err)
		}
	}
	message := "Si un compte adhérent correspond à cet e-mail, un code vient de t'être envoyé par e-mail."
	if form.Channel == models.CodeBySMS {
		message = "Si un compte adhérent correspond à cet e-mail, un code vient d'être envoyé par SMS au numéro enregistré. Rien reçu ? Demande-le par e-mail."
	}
	return web.JSON(map[string]any{"message": message}).WithStatus(http.StatusAccepted)
}
