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
	case billing.AccountUpdated:
		box, err := models.FreshBox(ctx)
		if err != nil {
			return err
		}
		return setPaymentAccountReady(ctx, box, event.AccountReady)
	}
	// Providers send events twice or out of order: one at a time per subscription, all or nothing.
	return db.Transaction(ctx, func(ctx context.Context) error {
		return subscriptionEvent(ctx, provider, event)
	})
}

func subscriptionEvent(ctx context.Context, provider string, event billing.Event) error {
	sub, err := model.Query[models.Subscription]().With("offer", "user").LockForUpdate().Find(ctx, event.SubscriptionID)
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
		// A replayed or late checkout must not bring back a subscription that has ended since...
		values := db.Values{"payment_provider": provider}
		if sub.Status == models.Pending {
			values["status"] = models.Active
		}
		// From now on the provider charges every month: the box's own monthly billing stops...
		if event.SubscriptionRef != "" {
			values["provider_subscription_ref"] = event.SubscriptionRef
			values["payment_method"] = models.PayOnline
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
		// The provider retries a refused month and its notifications can come twice or late: the
		// member is warned once, and a month paid since stays paid...
		known, err := model.Query[models.Payment]().WhereEq("provider", provider).WhereEq("provider_ref", event.Reference).First(ctx)
		if err == nil && (known.Status == "paid" || known.Status == "failed") {
			return nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, _, err := model.UpdateOrCreate[models.Payment](ctx,
			db.Values{"provider": provider, "provider_ref": event.Reference},
			db.Values{"user_id": sub.UserID, "subscription_id": sub.ID, "amount_cents": event.AmountCents,
				"status": "failed", "method": models.PayOnline, "label": sub.Offer.Name, "failure_reason": event.FailureReason}); err != nil {
			return err
		}
		if sub.Status == models.Active {
			if err := model.Update(ctx, &sub, db.Values{"status": models.PastDue}); err != nil {
				return err
			}
		}
		return Notify(ctx, "payment_failed", *sub.User, map[string]string{"montant": Euros(event.AmountCents), "libelle": sub.Offer.Name})

	case billing.SubscriptionEnded:
		values := db.Values{"status": models.Ended, "cancelled_at": date.Now(ctx)}
		// A subscription stopped at the end of its last day keeps that day as its end...
		today, err := boxToday(ctx)
		if err != nil {
			return err
		}
		if sub.EndDate == nil || sub.EndDate.After(today) {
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
		values := db.Values{"status": "paid", "paid_at": now, "provider": provider, "provider_ref": ref, "method": models.PayOnline}
		// The provider prorates from the day the member paid, not from the start date the box planned...
		if amount > 0 {
			values["amount_cents"] = amount
		}
		return model.Update(ctx, &pending, values)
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
	// The same refusal reported again is already recorded, and the member already warned...
	if event.Kind == billing.ChargeFailed && payment.Status == "failed" && payment.ProviderRef == event.Reference {
		return nil
	}
	if event.Kind == billing.ChargeSucceeded {
		return db.Transaction(ctx, func(ctx context.Context) error {
			if err := model.Update(ctx, &payment, db.Values{"status": "paid", "paid_at": date.Now(ctx), "failure_reason": "",
				"provider": provider, "provider_ref": event.Reference}); err != nil {
				return err
			}
			if err := RestoreGoodStanding(ctx, payment.SubscriptionID); err != nil {
				return err
			}
			return bookPurchase(ctx, payment)
		})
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
