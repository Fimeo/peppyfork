// Package paymentaccounts connects the box's own payment account to the platform (Stripe
// Connect), at /parametres/paiement-en-ligne.
package paymentaccounts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// Store sends the owner to the provider's pages, where the box's account is opened or finished.
func Store(r *web.Request) *web.Response {
	link, err := actions.ConnectPaymentAccount(r, *models.CurrentUser(r))
	if err != nil {
		return support.Outcome(r, err, "")
	}
	return inertia.Location(link)
}

// Show is where the provider sends the owner back: the account takes payments, or the provider
// still checks it.
func Show(r *web.Request) *web.Response {
	ready, err := actions.RefreshPaymentAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	if ready {
		inertia.Flash(r, "toast", "Le compte Stripe de la box est relié : les adhérents peuvent payer en ligne.")
	} else {
		inertia.Flash(r, "toast", "Stripe vérifie encore le compte de la box : le paiement en ligne s'ouvrira dès qu'il l'aura validé.")
	}
	return web.Redirect("/parametres/facturation")
}
