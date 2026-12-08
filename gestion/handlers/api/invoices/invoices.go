// Package invoices shows members their own invoices and credit notes through the API.
package invoices

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/invoices"
	"app/models"
)

type Invoice struct {
	ID             int64                `json:"id"`
	Kind           string               `json:"kind"`
	Number         string               `json:"number"`
	IssuedAt       time.Time            `json:"issued_at"`
	TotalInclCents int64                `json:"total_incl_cents"`
	PaymentMethod  string               `json:"payment_method"`
	Reason         string               `json:"reason"`
	Lines          []models.InvoiceLine `json:"lines"`
}

func Index(r *web.Request) *web.Response {
	found, err := model.Query[models.Invoice]().WhereEq("user_id", models.CurrentUser(r).ID).
		OrderByRaw("issued_at desc, id desc").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]Invoice, len(found))
	for i, inv := range found {
		lines := inv.Lines.V
		if lines == nil {
			lines = []models.InvoiceLine{}
		}
		list[i] = Invoice{ID: inv.ID, Kind: inv.Kind, Number: inv.Number, IssuedAt: inv.IssuedAt,
			TotalInclCents: inv.TotalInclCents, PaymentMethod: inv.PaymentMethod, Reason: inv.Reason, Lines: lines}
	}
	return web.JSON(map[string]any{"data": list})
}

func Show(r *web.Request) *web.Response {
	id, _ := r.PathInt("invoice")
	inv, err := model.Query[models.Invoice]().With("credited_invoice").WhereEq("user_id", models.CurrentUser(r).ID).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return invoices.PDF(r, inv)
}
