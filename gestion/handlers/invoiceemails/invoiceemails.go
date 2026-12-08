// Package invoiceemails sends an invoice or a credit note to its customer, with its PDF.
package invoiceemails

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	inv, err := model.FromRoute[models.Invoice](r, "invoice")
	if err != nil {
		return web.Fail(err)
	}
	return support.Outcome(r, actions.EmailInvoice(r, inv, true), inv.Title()+" "+inv.Number+" envoyée par e-mail")
}
