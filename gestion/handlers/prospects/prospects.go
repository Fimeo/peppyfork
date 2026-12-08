package prospects

import (
	"strings"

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

type Filters struct {
	Status   string `json:"statut"`
	Source   string `json:"source"`
	Assigned int64  `json:"responsable"`
	Q        string `json:"q"`
}

type statusCount struct {
	Status string `db:"status"`
	N      int64  `db:"n"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Prospect]().With("assigned_to", "booking.class.class_type")
	switch filters.Status {
	case "":
		q = q.WhereIn("status", models.OpenProspectStatuses)
	case "tous":
	default:
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Source != "" {
		q = q.WhereEq("source", filters.Source)
	}
	if filters.Assigned != 0 {
		q = q.WhereEq("assigned_to_id", filters.Assigned)
	}
	if term := strings.TrimSpace(filters.Q); term != "" {
		like := "%" + term + "%"
		q = q.WhereRaw("(first_name || ' ' || last_name ilike ? or email ilike ? or phone ilike ?)", like, like, like)
	}
	page, err := q.OrderByRaw("next_follow_up asc nulls last").Latest("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	page = page.Map(func(p models.Prospect) models.Prospect {
		p.AssignedTo = p.AssignedTo.Card()
		return p
	})

	rows, err := db.Select[statusCount](r, `select status, count(*) as n from prospects group by status`)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int64{"": 0, "tous": 0}
	for _, row := range rows {
		counts[row.Status] = row.N
		counts["tous"] += row.N
		if row.Status != string(models.ProspectConverted) && row.Status != string(models.ProspectLost) {
			counts[""] += row.N
		}
	}

	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	due, err := model.Query[models.Prospect]().With("assigned_to").WhereIn("status", models.OpenProspectStatuses).
		WhereNotNull("next_follow_up").WhereLe("next_follow_up", date.TodayIn(r, box.Location())).
		OrderBy("next_follow_up").OrderBy("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range due {
		due[i].AssignedTo = due[i].AssignedTo.Card()
	}

	options, err := support.PlanningOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	trials, err := actions.TrialClasses(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := trials.Limit(80).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Prospects/Index", inertia.Props{
		"prospects": page, "filters": filters, "counts": counts, "due": due,
		"staff": options.Coaches, "classes": classes, "levels": models.ProspectLevels,
	})
}

type Form struct {
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	Email        string     `json:"email" transform:"lowercase"`
	Phone        string     `json:"phone"`
	Level        string     `json:"level"`
	Goal         string     `json:"goal"`
	Source       string     `json:"source"`
	Status       string     `json:"status"`
	LostReason   string     `json:"lost_reason"`
	Notes        string     `json:"notes"`
	NextFollowUp *date.Date `json:"next_follow_up"`
	AssignedToID *int64     `json:"assigned_to_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Required, rule.Max(80)),
		rule.Field(&f.LastName, rule.Max(80)),
		rule.Field(&f.Email, rule.When(f.Phone == "", rule.Required), rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.When(f.Email == "", rule.Required), rule.Regex(`^[+0-9 ().-]{6,30}$`)),
		rule.Field(&f.Level, rule.In("", "beginner", "active", "crossfit")),
		rule.Field(&f.Goal, rule.Max(1000)),
		rule.Field(&f.Source, rule.Required, rule.In(models.ProspectSources...)),
		rule.Field(&f.Status, rule.Required, rule.In("new", "contacted", "trial_booked", "trial_done", "converted", "lost")),
		rule.Field(&f.LostReason, rule.When(f.Status == string(models.ProspectLost), rule.Required), rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.AssignedToID, rule.Exists("users", "id")),
	)
}

func (f Form) values() db.Values {
	lost := f.LostReason
	if f.Status != string(models.ProspectLost) {
		lost = ""
	}
	return db.Values{"first_name": f.FirstName, "last_name": f.LastName, "email": f.Email, "phone": f.Phone,
		"level": f.Level, "goal": f.Goal, "source": f.Source, "status": f.Status, "lost_reason": lost, "notes": f.Notes,
		"next_follow_up": f.NextFollowUp, "assigned_to_id": f.AssignedToID}
}

// Store records someone the desk met, called or heard of...
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.Prospect{FirstName: form.FirstName, LastName: form.LastName, Email: form.Email, Phone: form.Phone,
		Level: form.Level, Goal: form.Goal, Source: form.Source, Status: models.ProspectStatus(form.Status),
		LostReason: form.LostReason, Notes: form.Notes, NextFollowUp: form.NextFollowUp, AssignedToID: form.AssignedToID}
	if form.Status == string(models.ProspectConverted) {
		p.ConvertedAt = new(date.Now(r))
	}
	return support.Outcome(r, model.Create(r, &p), "Prospect ajouté : "+p.Name())
}

func Update(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Prospect](r, "prospect")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	values := form.values()
	if form.Status == string(models.ProspectConverted) && p.ConvertedAt == nil {
		values["converted_at"] = date.Now(r)
	}
	return support.Outcome(r, model.Update(r, &p, values), "Prospect enregistré")
}

func Destroy(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Prospect](r, "prospect")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, model.Delete(r, &p), "Prospect supprimé")
}
