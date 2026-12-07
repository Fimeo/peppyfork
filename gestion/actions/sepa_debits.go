package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/billing"
	"app/models"
	"app/services"
)

// DebitDuePayments asks the payment provider to debit every SEPA payment that is due, for members
// whose IBAN was saved there as a mandate. The payment keeps waiting until the provider reports
// the outcome; the others (no mandate, another provider) stay for the box's own SEPA file...
func DebitDuePayments(ctx context.Context) (int, error) {
	provider := services.From(ctx).Payments
	if !provider.Enabled() {
		return 0, nil
	}
	today, err := boxToday(ctx)
	if err != nil {
		return 0, err
	}
	payments, err := model.Query[models.Payment]().With("user").
		WhereEq("status", "pending").WhereEq("method", "sepa").WhereEq("provider_ref", "").
		WhereNotNull("user_id").WhereLe("due_date", today).OrderBy("id").Get(ctx)
	if err != nil {
		return 0, err
	}
	asked := 0
	var failures []error
	for _, payment := range payments {
		member := payment.User
		if member == nil || member.PaymentMandateRef == "" || member.PaymentProvider != provider.Name() || payment.AmountCents <= 0 {
			continue
		}
		ref, err := provider.Charge(ctx, billing.Charge{
			CustomerRef: member.PaymentCustomerRef, MandateRef: member.PaymentMandateRef, PaymentID: payment.ID,
			AmountCents: payment.AmountCents, Label: payment.Label, Attempt: fmt.Sprint(payment.UpdatedAt.Unix()),
		})
		if err != nil {
			// One refused call must not hold back the other members' debits: it is tried again tomorrow...
			slog.WarnContext(ctx, "SEPA debit could not be asked.", "provider", provider.Name(), "payment_id", payment.ID, "error", err)
			failures = append(failures, fmt.Errorf("paiement %d : %w", payment.ID, err))
			continue
		}
		if err := model.Update(ctx, &payment, db.Values{"provider": provider.Name(), "provider_ref": ref}); err != nil {
			return asked, err
		}
		asked++
	}
	return asked, errors.Join(failures...)
}
