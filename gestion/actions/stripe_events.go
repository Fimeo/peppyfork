package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type StripeEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

type stripeObject struct {
	ID                  string            `json:"id"`
	Subscription        string            `json:"subscription"`
	AmountPaid          int64             `json:"amount_paid"`
	AmountDue           int64             `json:"amount_due"`
	AmountTotal         int64             `json:"amount_total"`
	Metadata            map[string]string `json:"metadata"`
	SubscriptionDetails struct {
		Metadata map[string]string `json:"metadata"`
	} `json:"subscription_details"`
	Parent struct {
		SubscriptionDetails struct {
			Metadata     map[string]string `json:"metadata"`
			Subscription string            `json:"subscription"`
		} `json:"subscription_details"`
	} `json:"parent"`
	LastFinalizationError *struct {
		Message string `json:"message"`
	} `json:"last_finalization_error"`
}

func (o stripeObject) subscriptionRef() int64 {
	for _, m := range []map[string]string{o.Metadata, o.SubscriptionDetails.Metadata, o.Parent.SubscriptionDetails.Metadata} {
		if id, err := strconv.ParseInt(m["subscription_id"], 10, 64); err == nil {
			return id
		}
	}
	return 0
}

// HandleStripeEvent keeps subscriptions and payments in step with what Stripe reports...
func HandleStripeEvent(ctx context.Context, event StripeEvent) error {
	var obj stripeObject
	if err := json.Unmarshal(event.Data.Object, &obj); err != nil {
		return err
	}
	sub, err := model.Query[models.Subscription]().With("offer", "user").Find(ctx, obj.subscriptionRef())
	if errors.Is(err, sql.ErrNoRows) {
		slog.InfoContext(ctx, "Stripe event ignored: no matching subscription.",
			"event_id", event.ID, "event_type", event.Type, "subscription_id", obj.subscriptionRef())
		return nil
	}
	if err != nil {
		return err
	}

	switch event.Type {
	case "checkout.session.completed":
		values := db.Values{"status": models.Active}
		if obj.Subscription != "" {
			values["stripe_subscription_id"] = obj.Subscription
		}
		if err := model.Update(ctx, &sub, values); err != nil {
			return err
		}
		if obj.Subscription == "" {
			return settlePending(ctx, sub, obj.ID, obj.AmountTotal)
		}
		return nil

	case "invoice.paid":
		if err := settlePending(ctx, sub, obj.ID, obj.AmountPaid); err != nil {
			return err
		}
		if sub.Status == models.PastDue || sub.Status == models.Pending {
			return model.Update(ctx, &sub, db.Values{"status": models.Active})
		}
		return nil

	case "invoice.payment_failed":
		reason := "Paiement refusé"
		if obj.LastFinalizationError != nil {
			reason = obj.LastFinalizationError.Message
		}
		payment := models.Payment{
			UserID: &sub.UserID, SubscriptionID: &sub.ID, AmountCents: obj.AmountDue, Status: "failed",
			Method: "stripe", StripeRef: obj.ID, Label: sub.Offer.Name, FailureReason: reason,
		}
		if _, _, err := model.UpdateOrCreate[models.Payment](ctx,
			db.Values{"stripe_ref": obj.ID},
			db.Values{"user_id": payment.UserID, "subscription_id": payment.SubscriptionID, "amount_cents": payment.AmountCents,
				"status": "failed", "method": "stripe", "label": payment.Label, "failure_reason": reason}); err != nil {
			return err
		}
		if err := model.Update(ctx, &sub, db.Values{"status": models.PastDue}); err != nil {
			return err
		}
		return Notify(ctx, "payment_failed", *sub.User, map[string]string{"montant": Euros(obj.AmountDue), "libelle": sub.Offer.Name})

	case "customer.subscription.deleted":
		return model.Update(ctx, &sub, db.Values{"status": models.Ended, "cancelled_at": date.Now(ctx), "end_date": date.Today(ctx)})
	}
	return nil
}

// settlePending marks the subscription's waiting payment as paid, or records a new one...
func settlePending(ctx context.Context, sub models.Subscription, ref string, amount int64) error {
	now := date.Now(ctx)
	// A refused invoice paid on a later attempt keeps its reference: the same payment becomes paid...
	known, err := model.Query[models.Payment]().WhereEq("stripe_ref", ref).First(ctx)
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
		return model.Update(ctx, &pending, db.Values{"status": "paid", "paid_at": now, "stripe_ref": ref, "method": "stripe"})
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
		Method: "stripe", StripeRef: ref, Label: label, PaidAt: &now,
	}
	return model.Create(ctx, &payment)
}
