package members

import (
	"strconv"

	"go.laravel.com/date"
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
	filters := Filters{Status: "actifs", Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if filters.Format == "json" {
		results, err := search(r, filters.Q)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(results)
	}
	page, err := list(r, filters)
	if err != nil {
		return web.Fail(err)
	}
	offers, err := model.Query[models.Offer]().OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := statusCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Members/Index", inertia.Props{"members": page, "filters": filters, "offers": offers, "counts": counts})
}

type Form struct {
	FirstName               string     `json:"first_name"`
	LastName                string     `json:"last_name"`
	Email                   string     `json:"email" transform:"lowercase"`
	Phone                   string     `json:"phone"`
	Birthdate               *date.Date `json:"birthdate"`
	Address                 string     `json:"address"`
	Zip                     string     `json:"zip"`
	City                    string     `json:"city"`
	EmergencyContact        string     `json:"emergency_contact"`
	MedicalCertificateUntil *date.Date `json:"medical_certificate_until"`
	Notes                   string     `json:"notes"`
	Source                  string     `json:"source"`
	SendWelcome             bool       `json:"send_welcome"`
}

func (f *Form) Rules(r *web.Request) (validation.Rules, error) {
	unique := rule.Unique("users", "email")
	if id, err := r.PathInt("member"); err == nil {
		unique = unique.Ignore(id)
	}
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(80)),
		rule.Field(&f.LastName, rule.Required, rule.Max(80)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Message(unique, emailTaken)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Zip, rule.Max(10)),
		rule.Field(&f.City, rule.Max(80)),
		rule.Field(&f.EmergencyContact, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.Source, rule.Max(80)),
	), nil
}

const emailTaken = "Cet e-mail est déjà utilisé par un autre compte."

func (f Form) values() db.Values {
	return db.Values{"first_name": f.FirstName, "last_name": f.LastName, "email": f.Email, "phone": f.Phone,
		"birthdate": f.Birthdate, "address": f.Address, "zip": f.Zip, "city": f.City, "emergency_contact": f.EmergencyContact,
		"medical_certificate_until": f.MedicalCertificateUntil, "notes": f.Notes, "source": f.Source}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	member, err := actions.CreateAccount(r, models.User{FirstName: form.FirstName, LastName: form.LastName, Email: form.Email,
		Phone: form.Phone, Birthdate: form.Birthdate, Address: form.Address, Zip: form.Zip, City: form.City,
		EmergencyContact: form.EmergencyContact, MedicalCertificateUntil: form.MedicalCertificateUntil,
		Notes: form.Notes, Source: form.Source, Role: models.Member}, form.SendWelcome)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Compte créé pour "+member.Name())
	return web.Redirect("/adherents/" + strconv.FormatInt(member.ID, 10))
}

func Show(r *web.Request) *web.Response {
	id, _ := r.PathInt("member")
	member, err := model.Query[models.User]().WhereEq("role", models.Member).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	profile, err := loadProfile(r, member, models.CurrentUser(r).IsAdmin())
	if err != nil {
		return web.Fail(err)
	}
	if err := addFollowUp(r, profile, member, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Members/Show", profile)
}

func Update(r *web.Request) *web.Response {
	member, err := model.Query[models.User]().Scope(models.Members).FromRoute(r, "member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Update(r, &member, form.values()), "Fiche mise à jour")
}
