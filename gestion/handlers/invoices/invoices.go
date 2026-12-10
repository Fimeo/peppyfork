// Package invoices lists the invoices and credit notes the box issued, and serves each one as a PDF.
package invoices

import (
	"bytes"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Filters struct {
	From string `json:"du"`
	To   string `json:"au"`
	Kind string `json:"type"`
	Q    string `json:"q"`
}

// Query keeps the documents issued between the two days, both included, in the box's time zone.
func (f Filters) Query(r *web.Request) *model.Builder[models.Invoice] {
	q := model.Query[models.Invoice]()
	loc := support.Location(r)
	if from, err := date.Parse(f.From); err == nil {
		q = q.WhereGe("issued_at", from.In(loc))
	}
	if to, err := date.Parse(f.To); err == nil {
		q = q.WhereLt("issued_at", to.AddDays(1).In(loc))
	}
	if f.Kind == models.InvoiceKind || f.Kind == models.CreditNoteKind {
		q = q.WhereEq("kind", f.Kind)
	}
	if f.Q != "" {
		like := "%" + f.Q + "%"
		q = q.WhereRaw("(number ilike ? or customer_name ilike ? or customer_email ilike ?)", like, like, like)
	}
	return q
}

type Totals struct {
	Invoiced int64 `json:"invoiced"`
	Credited int64 `json:"credited"`
	Vat      int64 `json:"vat"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := filters.Query(r).With("credited_invoice").OrderByRaw("issued_at desc, id desc").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	var totals Totals
	err = filters.Query(r).Select("id").Reselect().SelectRaw(`
		coalesce(sum(total_incl_cents) filter (where kind <> ?), 0)::bigint as invoiced,
		coalesce(sum(total_incl_cents) filter (where kind = ?), 0)::bigint as credited,
		coalesce(sum(case when kind = ? then -total_vat_cents else total_vat_cents end), 0)::bigint as vat`,
		models.CreditNoteKind, models.CreditNoteKind, models.CreditNoteKind).FirstInto(r, &totals)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Invoices/Index", inertia.Props{"invoices": page, "filters": filters, "totals": totals})
}

func Show(r *web.Request) *web.Response {
	id, _ := r.PathInt("invoice")
	inv, err := model.Query[models.Invoice]().With("credited_invoice").Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return PDF(r, inv)
}

// PDF answers with the document, to open in the browser or save.
func PDF(r *web.Request, inv models.Invoice) *web.Response {
	return web.Attachment(inv.FileName(), bytes.NewReader(actions.InvoicePDF(inv, support.Location(r)))).
		WithHeader("Cache-Control", "private, no-store")
}
