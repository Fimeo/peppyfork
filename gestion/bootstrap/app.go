package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/tenancy"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Bare:      routes.Webhooks,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Behind a reverse proxy (Traefik on Dokploy), its X-Forwarded-* headers give the
			// visitor's IP, which the login limits count, and the https scheme of the links.
			m.Proxies = trustedProxies()
			// The box comes first: every query after it, the session's user included, reads only
			// that box's rows.
			m.Global.Prepend(tenancy.Identify{Config: func(ctx context.Context) tenancy.Config {
				return services.From(ctx).Tenancy
			}})
			m.Web.Prepend(tenancy.Require{})
			m.API.Prepend(tenancy.Require{})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Replace(middleware.TrimStrings{Except: []string{"password", "body"}})
		},
		Errors: web.Errors{Render: renderError},
		Users:  []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mails.SMTP{
				Host:     app.Env().String("SMTP_HOST", "127.0.0.1"),
				Port:     app.Env().Int("SMTP_PORT", 1025),
				Username: app.Env().String("SMTP_USERNAME", ""),
				Password: app.Env().String("SMTP_PASSWORD", ""),
			})
			return nil
		},
		Views: resources.Views,

		Drivers:    []db.Driver{tenancy.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Features: features.All(),

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// renderError sends a form whose session expired back to itself with a notice, instead of the
// 403 page over the form.
func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().WithStatus(http.StatusSeeOther).With("status", "La page a expiré, recommence.")
	}
	return nil
}

type sharedUser struct {
	ID        int64       `json:"id"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Email     string      `json:"email"`
	Role      models.Role `json:"role"`
	IsAdmin   bool        `json:"is_admin"`
}

type sharedBox struct {
	Name    string `json:"name"`
	LogoURL string `json:"logo_url"`
	Checkin bool   `json:"checkin"`
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":            config.From(r).App.Name,
		"status":          r.Session().Get("status"),
		"online_payments": onlinePayments(r),
	}
	// Every page wears the box's colours, the login page too: the root view gets them before the
	// app starts (resources/views/app.html), so the default accent never flashes...
	if box, err := models.Box(r); err == nil {
		props["theme"] = box.Theme()
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if user := models.CurrentUser(r); user != nil {
		props["auth.user"] = sharedUser{
			ID: user.ID, FirstName: user.FirstName, LastName: user.LastName, Email: user.Email,
			Role: user.Role, IsAdmin: user.IsAdmin(),
		}
		box, err := models.Box(r)
		if err != nil {
			return nil, err
		}
		on, err := features.Of(r)
		if err != nil {
			return nil, err
		}
		props["features"] = on
		props["box"] = sharedBox{Name: box.Name, LogoURL: box.LogoURL(), Checkin: on[features.Checkin.Name()]}
		if user.IsStaff() && on[features.Tasks.Name()] {
			due, err := model.Query[models.Task]().Scope(models.OpenTasksOf(user)).Count(r)
			if err != nil {
				return nil, err
			}
			props["tasks_due"] = due
		}
	}
	return props, nil
}

type onlinePaymentsProp struct {
	Enabled bool   `json:"enabled"`
	Label   string `json:"label"`
}

func onlinePayments(r *web.Request) onlinePaymentsProp {
	provider := actions.Payments(r)
	return onlinePaymentsProp{Enabled: provider.Enabled(), Label: provider.Label()}
}

// trustedProxies lists the proxies named in TRUSTED_PROXIES, separated by commas ("*" trusts the
// one that calls the app).
func trustedProxies() []string {
	var proxies []string
	for proxy := range strings.SplitSeq(os.Getenv("TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}
	return proxies
}
