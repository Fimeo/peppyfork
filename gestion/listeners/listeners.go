package listeners

import (
	"context"
	"reflect"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = slices.Concat(
	audited[models.User]("member", "password", "remember_token", "last_login_at", "iban", "bic", "iban_holder", "payment_customer_ref", "payment_mandate_ref"),
	audited[models.BoxSettings]("box"),
	audited[models.ClassType]("class_type"),
	audited[models.ScheduleTemplate]("schedule_template"),
	audited[models.Class]("class"),
	audited[models.Booking]("booking"),
	audited[models.Workout]("workout"),
	audited[models.Offer]("offer"),
	audited[models.Subscription]("subscription", "checkout_url"),
	audited[models.Payment]("payment"),
	audited[models.PromoCode]("promo_code"),
	audited[models.Product]("product"),
	audited[models.Sale]("sale"),
	audited[models.FeedPost]("feed_post"),
	audited[models.EmailTemplate]("email_template"),
	audited[models.ReminderRule]("reminder_rule"),
	audited[models.CoachTimeEntry]("coach_time"),
	audited[models.Exercise]("exercise"),
	audited[models.Media]("media", "position", "thumb_path"),
	audited[models.Prospect]("prospect"),
	audited[models.NoShow]("no_show"),
	audited[models.MemberNote]("member_note", "body"),
	invoicing,
)

// invoicing issues an invoice whenever a payment becomes paid, and a credit note whenever a paid
// one stops being paid, inside the write that changed it, whatever made the change...
var invoicing = []laravel.Listener{
	laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[models.Payment]) error {
		return actions.SettleInvoicing(ctx, e.Model, "")
	}),
	laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[models.Payment]) error {
		change, ok := e.Changed("status")
		if !ok {
			return nil
		}
		old, _ := change.Old.(string)
		return actions.SettleInvoicing(ctx, e.Model, old)
	}),
}

// masked columns show in the history that they changed, never their value...
var masked = []string{"password", "iban", "bic", "iban_holder", "body"}

type auditable interface {
	AuditLabel() string
}

// audited records every create, update, and delete of M in the history, inside the same
// transaction, leaving out the columns named in hidden...
func audited[M auditable](entity string, hidden ...string) []laravel.Listener {
	hidden = append(hidden, "updated_at", "created_at")

	return []laravel.Listener{
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[M]) error {
			return actions.Record(ctx, "created", entity, idOf(e.Model), e.Model.AuditLabel(), nil)
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[M]) error {
			changes := map[string]models.Change{}
			for _, change := range e.Changes {
				if slices.Contains(hidden, change.Column) {
					if slices.Contains(masked, change.Column) {
						changes[change.Column] = models.Change{Old: "•••", New: "modifié"}
					}
					continue
				}
				changes[change.Column] = models.Change{Old: change.Old, New: change.New}
			}
			if len(changes) == 0 {
				return nil
			}
			return actions.Record(ctx, "updated", entity, idOf(e.Model), e.Model.AuditLabel(), changes)
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Deleted[M]) error {
			return actions.Record(ctx, "deleted", entity, idOf(e.Model), e.Model.AuditLabel(), nil)
		}),
	}
}

func idOf(m any) int64 {
	v := reflect.Indirect(reflect.ValueOf(m))
	if f := v.FieldByName("ID"); f.IsValid() && f.CanInt() {
		return f.Int()
	}
	return 0
}
