package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/billing"
	"app/models"
	"app/services"
	"app/tenancy"
)

// Payments is the payment provider of the box ctx acts for. With Stripe Connect, it is the box's
// own account once Stripe lets it take payments; until then the box has no online payment.
func Payments(ctx context.Context) billing.Provider {
	provider := services.From(ctx).Payments
	platform, ok := provider.(billing.Platform)
	if !ok || !platform.IsPlatform() {
		return provider
	}
	box, err := models.Box(ctx)
	if err != nil || box.StripeAccountID == nil || !box.StripeChargesEnabled {
		return billing.Offline{}
	}
	return platform.ForAccount(*box.StripeAccountID)
}

// PaymentAccount is where the box stands with its own payment account.
type PaymentAccount struct {
	// Needed is true when the installation is a platform: the box connects its own account.
	Needed    bool   `json:"needed"`
	Connected bool   `json:"connected"`
	Ready     bool   `json:"ready"`
	Provider  string `json:"provider"`
}

func PaymentAccountOf(ctx context.Context) (PaymentAccount, error) {
	platform, ok := services.From(ctx).Payments.(billing.Platform)
	if !ok || !platform.IsPlatform() {
		return PaymentAccount{}, nil
	}
	box, err := models.Box(ctx)
	if err != nil {
		return PaymentAccount{}, err
	}
	return PaymentAccount{Needed: true, Connected: box.StripeAccountID != nil, Ready: box.StripeChargesEnabled,
		Provider: platform.Label()}, nil
}

// ConnectPaymentAccount opens the box's own account on the platform, the first time, and returns
// the provider's page where the owner finishes it: who the box is, where its money goes. Only the
// owner connects the account the members' money lands on.
func ConnectPaymentAccount(ctx context.Context, owner models.User) (string, error) {
	platform, ok := services.From(ctx).Payments.(billing.Platform)
	if !ok || !platform.IsPlatform() {
		return "", refuse("Le paiement en ligne n'est pas proposé sur cette installation.")
	}
	if owner.Role != models.Owner {
		return "", refuse("Seul le gérant relie le compte qui reçoit l'argent de la box.")
	}
	box, err := models.FreshBox(ctx)
	if err != nil {
		return "", err
	}
	if box.StripeAccountID == nil {
		email := box.Email
		if email == "" {
			email = owner.Email
		}
		account, err := platform.OpenAccount(ctx, billing.AccountOwner{BoxID: box.ID, Name: box.Name, Email: email})
		if err != nil {
			return "", err
		}
		if err := model.Update(ctx, &box, db.Values{"stripe_account_id": account}); err != nil {
			return "", err
		}
		if err := models.ForgetBox(ctx); err != nil {
			return "", err
		}
		slog.InfoContext(ctx, "Payment account opened.", "provider", platform.Name())
	}
	return platform.OnboardingURL(ctx, *box.StripeAccountID,
		BoxURL(ctx, "/parametres/facturation"), BoxURL(ctx, "/parametres/paiement-en-ligne"))
}

// RefreshPaymentAccount asks the provider whether the box's account takes payments yet, as the
// owner comes back from its pages (the provider also says so later, by webhook).
func RefreshPaymentAccount(ctx context.Context) (bool, error) {
	platform, ok := services.From(ctx).Payments.(billing.Platform)
	if !ok || !platform.IsPlatform() {
		return false, nil
	}
	box, err := models.FreshBox(ctx)
	if err != nil || box.StripeAccountID == nil {
		return false, err
	}
	ready, err := platform.AccountReady(ctx, *box.StripeAccountID)
	if err != nil {
		return false, err
	}
	return ready, setPaymentAccountReady(ctx, box, ready)
}

func setPaymentAccountReady(ctx context.Context, box models.BoxSettings, ready bool) error {
	if box.StripeChargesEnabled == ready {
		return nil
	}
	if err := model.Update(ctx, &box, db.Values{"stripe_charges_enabled": ready}); err != nil {
		return err
	}
	return models.ForgetBox(ctx)
}

// PaymentEventBox is the box a provider's notification is about: the box whose account it
// happened on, for a platform; otherwise the box of the address it was posted to. found is false
// for a notification of no box, such as one of the platform's own account.
func PaymentEventBox(ctx context.Context, event billing.Event) (boxCtx context.Context, found bool, err error) {
	platform, ok := services.From(ctx).Payments.(billing.Platform)
	if !ok || !platform.IsPlatform() {
		_, found = tenancy.ID(ctx)
		return ctx, found, nil
	}
	if event.Account == "" {
		return ctx, false, nil
	}
	ids, err := model.Query[models.BoxSettings]().WhereEq("stripe_account_id", event.Account).Pluck[int64](tenancy.Without(ctx), "id")
	if err != nil || len(ids) == 0 {
		return ctx, false, err
	}
	return tenancy.With(ctx, ids[0]), true, nil
}
