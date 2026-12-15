// Package billingsettings sets what the box's invoices say about it (legal name, SIRET, VAT) and
// how refused payments are followed up.
package billingsettings

import (
	"fmt"
	"strings"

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

// DunningTemplates are the emails a follow-up step may send.
var DunningTemplates = []string{"payment_reminder_1", "payment_reminder_2", "payment_reminder_3"}

type templateOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

func Show(r *web.Request) *web.Response {
	box, err := models.FreshBox(r)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]templateOption, 0, len(DunningTemplates))
	for _, key := range DunningTemplates {
		if d, ok := actions.DefaultTemplateFor(key); ok {
			options = append(options, templateOption{Key: key, Label: d.Label})
		}
	}
	account, err := actions.PaymentAccountOf(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Billing", inertia.Props{"box": box, "templates": options,
		"vatExemptMention": models.VatExemptMention, "paymentAccount": account})
}

type Step struct {
	Days     int64  `json:"days"`
	Template string `json:"template"`
}

func (s *Step) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Days, rule.Required, rule.Between(1, 120)),
		rule.Field(&s.Template, rule.Required, rule.In(DunningTemplates...)),
	)
}

type Form struct {
	LegalName          string `json:"legal_name"`
	LegalForm          string `json:"legal_form"`
	Siret              string `json:"siret"`
	VatNumber          string `json:"vat_number"`
	VatExempt          bool   `json:"vat_exempt"`
	VatRateServices    int64  `json:"vat_rate_services"`
	VatRateGoods       int64  `json:"vat_rate_goods"`
	InvoiceFooter      string `json:"invoice_footer"`
	InvoiceEmail       bool   `json:"invoice_email"`
	DunningSteps       []Step `json:"dunning_steps"`
	DunningSuspendDays int64  `json:"dunning_suspend_days"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LegalName, rule.Max(150)),
		rule.Field(&f.LegalForm, rule.Max(200)),
		rule.Field(&f.Siret, rule.Regex(`^(\d{14}|\d{3} ?\d{3} ?\d{3} ?\d{5})$`)),
		rule.Field(&f.VatNumber, rule.Max(20), rule.Regex(`^(?i)[a-z]{2}[0-9a-z ]{2,15}$`)),
		rule.Field(&f.VatRateServices, rule.Between(0, 3000)),
		rule.Field(&f.VatRateGoods, rule.Between(0, 3000)),
		rule.Field(&f.InvoiceFooter, rule.Max(1000)),
		rule.Field(&f.DunningSteps, rule.Max(5)),
		rule.Field(&f.DunningSuspendDays, rule.Between(0, 120)),
	)
}

func Update(r *web.Request) *web.Response {
	box, err := models.FreshBox(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	steps := make([]models.DunningStep, 0, len(form.DunningSteps))
	for i, s := range form.DunningSteps {
		if i > 0 && s.Days <= form.DunningSteps[i-1].Days {
			return web.Invalid(fmt.Sprintf("dunning_steps.%d.days", i), "Chaque relance doit venir après la précédente.")
		}
		steps = append(steps, models.DunningStep{Days: s.Days, Template: s.Template})
	}
	values := db.Values{"legal_name": form.LegalName, "legal_form": form.LegalForm, "siret": form.Siret,
		"vat_number": strings.ToUpper(form.VatNumber), "vat_exempt": form.VatExempt, "vat_rate_services": form.VatRateServices,
		"vat_rate_goods": form.VatRateGoods, "invoice_footer": form.InvoiceFooter, "invoice_email": form.InvoiceEmail,
		"dunning_steps": db.NewJSON(steps), "dunning_suspend_days": form.DunningSuspendDays}
	if err := model.Update(r, &box, values); err != nil {
		return web.Fail(err)
	}
	if err := models.ForgetBox(r); err != nil {
		return web.Fail(err)
	}
	return support.Done(r, "Facturation et relances enregistrées")
}
