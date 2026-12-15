package sessions

import (
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/tenancy"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := tenancy.Key(r, "login:") + strings.ToLower(form.Email) + "|" + r.IP()
	// The try is counted before the password is checked, so a burst of parallel tries can't slip
	// past the limit...
	if _, err := rate.Attempt(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Trop de tentatives. Réessaie dans une minute."))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		slog.WarnContext(r, "Sign-in refused.", "ip", r.IP())
		return web.Invalid("email", "E-mail ou mot de passe incorrect.")
	}
	if err := rate.Clear(r, key); err != nil {
		slog.WarnContext(r, "Login attempts could not be cleared.", "user_id", user.ID, "error", err)
	}
	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"last_login_at": date.Now(r)}); err != nil {
		slog.WarnContext(r, "Last login could not be recorded.", "user_id", user.ID, "error", err)
	}

	return auth.RedirectIntended("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/connexion")
}
