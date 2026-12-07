package actions

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/billing"
	"app/models"
)

// HandlePaymentEvent keeps subscriptions and payments in step with what the payment provider
// reports, whatever the provider...
func HandlePaymentEvent(ctx context.Context, provider string, event billing.Event) error {
	switch event.Kind {
	case billing.Ignored:
		return nil
	case billing.ChargeSucceeded, billing.ChargeFailed:
		return settleCharge(ctx, provider, event)
	}

	sub, err := model.Query[models.Subscription]().With("offer", "user").Find(ctx, event.SubscriptionID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.InfoContext(ctx, "Payment event ignored: no matching subscription.",
			"provider", provider, "event_id", event.ID, "event_type", event.Type, "subscription_id", event.SubscriptionID)
		return nil
	}
	if err != nil {
		return err
	}

	switch event.Kind {
	case billing.CheckoutCompleted:
		values := db.Values{"status": models.Active, "payment_provider": provider}
		if event.SubscriptionRef != "" {
			values["provider_subscription_ref"] = event.SubscriptionRef
		}
		if err := model.Update(ctx, &sub, values); err != nil {
			return err
		}
		if event.Reference == "" {
			return nil
		}
		return settlePending(ctx, sub, provider, event.Reference, event.AmountCents)

	case billing.InvoicePaid:
		if err := settlePending(ctx, sub, provider, event.Reference, event.AmountCents); err != nil {
			return err
		}
		if sub.Status == models.PastDue || sub.Status == models.Pending {
			return model.Update(ctx, &sub, db.Values{"status": models.Active})
		}
		return nil

	case billing.InvoiceFailed:
		if _, _, err := model.UpdateOrCreate[models.Payment](ctx,
			db.Values{"provider": provider, "provider_ref": event.Reference},
			db.Values{"user_id": sub.UserID, "subscription_id": sub.ID, "amount_cents": event.AmountCents,
				"status": "failed", "method": models.PayOnline, "label": sub.Offer.Name, "failure_reason": event.FailureReason}); err != nil {
			return err
		}
		if err := model.Update(ctx, &sub, db.Values{"status": models.PastDue}); err != nil {
			return err
		}
		return Notify(ctx, "payment_failed", *sub.User, map[string]string{"montant": Euros(event.AmountCents), "libelle": sub.Offer.Name})

	case billing.SubscriptionEnded:
		values := db.Values{"status": models.Ended, "cancelled_at": date.Now(ctx)}
		// A subscription stopped at the end of its last day keeps that day as its end...
		if today := date.Today(ctx); sub.EndDate == nil || sub.EndDate.After(today) {
			values["end_date"] = today
		}
		return model.Update(ctx, &sub, values)
	}
	return nil
}

// settlePending marks the subscription's waiting payment as paid, or records a new one...
func settlePending(ctx context.Context, sub models.Subscription, provider, ref string, amount int64) error {
	now := date.Now(ctx)
	// A refused invoice paid on a later attempt keeps its reference: the same payment becomes paid...
	known, err := model.Query[models.Payment]().WhereEq("provider", provider).WhereEq("provider_ref", ref).First(ctx)
	if err == nil {
		if known.Status == "paid" {
			return nil
		}
		return model.Update(ctx, &known, db.Values{"status": "paid", "paid_at": now, "failure_reason": ""})
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	pending, err := model.Query[models.Payment]().WhereEq("subscription_id", sub.ID).WhereEq("status", "pending").OrderBy("id").First(ctx)
	if err == nil {
		return model.Update(ctx, &pending, db.Values{"status": "paid", "paid_at": now, "provider": provider, "provider_ref": ref, "method": models.PayOnline})
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	local := now.In(box.Location())
	label := sub.Offer.Name + " · " + frenchMonths[local.Month()] + " " + strconv.Itoa(local.Year())
	payment := models.Payment{
		UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: amount, Status: "paid",
		Method: models.PayOnline, Provider: provider, ProviderRef: ref, Label: label, PaidAt: &now,
	}
	return model.Create(ctx, &payment)
}

// settleCharge records the outcome of a debit the box asked for on a saved mandate...
func settleCharge(ctx context.Context, provider string, event billing.Event) error {
	payment, err := model.Query[models.Payment]().With("user").Find(ctx, event.PaymentID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.InfoContext(ctx, "Payment event ignored: no matching payment.",
			"provider", provider, "event_id", event.ID, "event_type", event.Type, "payment_id", event.PaymentID)
		return nil
	}
	if err != nil || payment.Status == "paid" {
		return err
	}
	if event.Kind == billing.ChargeSucceeded {
		if err := model.Update(ctx, &payment, db.Values{"status": "paid", "paid_at": date.Now(ctx), "failure_reason": "",
			"provider": provider, "provider_ref": event.Reference}); err != nil {
			return err
		}
		return RestoreGoodStanding(ctx, payment.SubscriptionID)
	}
	if err := model.Update(ctx, &payment, db.Values{"status": "failed", "failure_reason": event.FailureReason,
		"provider": provider, "provider_ref": event.Reference}); err != nil {
		return err
	}
	if payment.SubscriptionID != nil {
		if _, err := model.Query[models.Subscription]().WhereEq("id", *payment.SubscriptionID).WhereEq("status", models.Active).
			Update(ctx, db.Values{"status": models.PastDue}); err != nil {
			return err
		}
	}
	if payment.User == nil {
		return nil
	}
	return Notify(ctx, "payment_failed", *payment.User, map[string]string{"montant": Euros(payment.AmountCents), "libelle": payment.Label})
}

// RestoreGoodStanding puts a subscription back to active once none of its payments is refused...
func RestoreGoodStanding(ctx context.Context, subscriptionID *int64) error {
	if subscriptionID == nil {
		return nil
	}
	_, err := db.Exec(ctx, `update subscriptions set status = 'active', updated_at = now() where id = ? and status = 'past_due'
		and not exists (select 1 from payments where subscription_id = ? and status = 'failed')`, *subscriptionID, *subscriptionID)
	return err
}
