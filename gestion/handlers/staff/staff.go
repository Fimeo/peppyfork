package staff

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	team, err := model.Query[models.User]().WhereIn("role", []models.Role{models.Owner, models.Admin, models.Coach}).
		OrderByRaw("status, case role when 'owner' then 0 when 'admin' then 1 else 2 end, first_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Team/Index", inertia.Props{"team": team})
}

type Form struct {
	FirstName       string      `json:"first_name"`
	LastName        string      `json:"last_name"`
	Email           string      `json:"email" transform:"lowercase"`
	Phone           string      `json:"phone"`
	Role            models.Role `json:"role"`
	HourlyRateCents int64       `json:"hourly_rate_cents"`
	Color           string      `json:"color"`
	Status          string      `json:"status"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := rule.Unique("users", "email")
	if id, err := r.PathInt("member"); err == nil {
		unique = unique.Ignore(id)
	}
	roles := []models.Role{models.Admin, models.Coach}
	if models.CurrentUser(r).Role == models.Owner {
		roles = append(roles, models.Owner)
	}
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(80)),
		rule.Field(&f.LastName, rule.Required, rule.Max(80)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Message(unique, "Cet e-mail est déjà utilisé par un autre compte.")),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Role, rule.Required, rule.In(roles...)),
		rule.Field(&f.HourlyRateCents, rule.Min(0)),
		rule.Field(&f.Color, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
		rule.Field(&f.Status, rule.In("active", "archived")),
	), nil
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageStaff(nil)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.CreateAccount(r, models.User{FirstName: form.FirstName, LastName: form.LastName, Email: form.Email,
		Phone: form.Phone, Role: form.Role, HourlyRateCents: form.HourlyRateCents, Color: form.Color}, true)
	return support.Outcome(r, err, form.FirstName+" a rejoint l'équipe, ses accès lui sont envoyés par e-mail")
}

func Update(r *web.Request) *web.Response {
	member, err := model.FromRoute[models.User](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageStaff(&member)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if member.ID == models.CurrentUser(r).ID && (form.Status == "archived" || form.Role != member.Role) {
		return support.Refuse(r, "Tu ne peux pas changer ton propre rôle ni archiver ton compte.")
	}
	return support.Outcome(r, model.Update(r, &member, db.Values{"first_name": form.FirstName, "last_name": form.LastName,
		"email": form.Email, "phone": form.Phone, "role": form.Role, "hourly_rate_cents": form.HourlyRateCents,
		"color": form.Color, "status": form.Status}), "Fiche de "+form.FirstName+" mise à jour")
}
