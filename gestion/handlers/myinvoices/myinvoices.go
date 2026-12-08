// Package myinvoices shows members their own invoices and credit notes.
package myinvoices

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/invoices"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	list, err := model.Query[models.Invoice]().With("credited_invoice").WhereEq("user_id", me.ID).
		OrderByRaw("issued_at desc, id desc").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MySpace/Invoices", inertia.Props{"invoices": list})
}

func Show(r *web.Request) *web.Response {
	id, _ := r.PathInt("invoice")
	inv, err := model.Query[models.Invoice]().With("credited_invoice").WhereEq("user_id", models.CurrentUser(r).ID).Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return invoices.PDF(r, inv)
}
