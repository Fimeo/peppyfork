// Package tokens signs members in to the REST API: a token per device, sent as a bearer token,
// revoked when they sign out or once their account is archived.
package tokens

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api"
	"app/models"
	"app/tenancy"
)

// User is the API's request guard: the active member whose token the request carries.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}
	token, err := model.Query[models.APIToken]().With("user").WhereEq("token_hash", models.HashAPIToken(plain)).First(r)
	if _, err := auth.Found(&token, err); err != nil || token.User == nil {
		return nil, err
	}
	user := token.User
	if user.Status != "active" || user.Role != models.Member {
		return nil, nil
	}
	now := date.Now(r)
	lastUse := token.CreatedAt
	if token.LastUsedAt != nil {
		lastUse = *token.LastUsedAt
	}
	if now.Sub(lastUse) > models.APITokenIdleLimit {
		_, err := model.Query[models.APIToken]().WhereEq("id", token.ID).Delete(r)
		return nil, err
	}
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) > time.Hour {
		if err := model.Update(r, &token, db.Values{"last_used_at": now}); err != nil {
			slog.WarnContext(r, "API token use could not be recorded.", "token_id", token.ID, "error", err)
		}
	}
	return user, nil
}

// Login signs in with the password, or with the code just sent by email or text message.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Code     string `json:"code"`
	Device   string `json:"device"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.When(f.Code == "", rule.Required)),
		rule.Field(&f.Code, rule.Max(10)),
		rule.Field(&f.Device, rule.Max(100)),
	)
}

type Issued struct {
	Token string      `json:"token"`
	User  api.Profile `json:"user"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := tenancy.Key(r, "api-login:") + strings.ToLower(form.Email) + "|" + r.IP()
	// Counted before the credentials are checked, so parallel tries can't slip past the limit; the
	// account's own limit, whatever the address, keeps a 6-digit code out of reach...
	_, err = rate.Attempt(r, key, limit)
	if err == nil {
		_, err = rate.Attempt(r, tenancy.Key(r, "api-login-account:")+strings.ToLower(form.Email), rate.PerHour(20))
	}
	if err != nil {
		if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Abortf(429, "Trop de tentatives. Réessaie dans une minute.")
		}
		return web.Fail(err)
	}

	user, err := signIn(r, form)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		slog.WarnContext(r, "API sign-in refused.", "ip", r.IP(), "with_code", form.Code != "")
		if form.Code != "" {
			return web.Invalid("code", "Code incorrect ou expiré : demande-en un nouveau.")
		}
		return web.Invalid("email", "E-mail ou mot de passe incorrect.")
	}
	if user.Role != models.Member {
		return web.Invalid("email", "Ce compte est un compte de l'équipe : utilise le back-office.")
	}
	if err := rate.Clear(r, key); err != nil {
		slog.WarnContext(r, "Login attempts could not be cleared.", "user_id", user.ID, "error", err)
	}
	plain, err := models.IssueAPIToken(r, *user, strings.TrimSpace(form.Device))
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "API token issued.", "user_id", user.ID, "with_code", form.Code != "")
	if err := model.Update(r, user, db.Values{"last_login_at": date.Now(r)}); err != nil {
		slog.WarnContext(r, "Last login could not be recorded.", "user_id", user.ID, "error", err)
	}
	return web.Created(Issued{Token: plain, User: api.ProfileOf(*user)})
}

// signIn finds the active account the password or the code opens, if any.
func signIn(r *web.Request, form Login) (*models.User, error) {
	if form.Code == "" {
		return auth.Validate[models.User](r, form.Email, form.Password)
	}
	member, err := model.Query[models.User]().WhereEq("status", "active").WhereEq("role", models.Member).
		WhereEq("email", form.Email).First(r)
	if _, err := auth.Found(&member, err); err != nil || member.ID == 0 {
		return nil, err
	}
	valid, err := actions.UseLoginCode(r, member, form.Code)
	if err != nil || !valid {
		return nil, err
	}
	return &member, nil
}

func Destroy(r *web.Request) *web.Response {
	_, err := model.Query[models.APIToken]().WhereEq("token_hash", models.HashAPIToken(r.BearerToken())).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
