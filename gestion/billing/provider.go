// Package billing is what the app asks of an online payment provider: customers, payment pages,
// SEPA mandates and their debits, the life of a monthly subscription, and the events the provider
// sends back. Stripe is one Provider; another provider, or a solution of the box's own, is another
// implementation of the same interface, chosen with PAYMENT_PROVIDER.
package billing

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var ErrDisabled = errors.New("aucun prestataire de paiement en ligne n'est configuré : l'app fonctionne en mode démo")

type Provider interface {
	// Name is the provider's key, as stored next to the references it hands out and as the last
	// segment of its webhook URL (/webhooks/{name})...
	Name() string
	// Label is how the box's team reads the provider's name...
	Label() string
	Enabled() bool

	CreateCustomer(ctx context.Context, c Customer) (string, error)
	// CheckoutURL is a page where the member pays a membership (then charged every month) or a
	// one-off formula...
	CheckoutURL(ctx context.Context, c Checkout) (string, error)
	// SaveMandate registers an IBAN with the mandate the member signed at the front desk, and
	// returns the reference to charge it with...
	SaveMandate(ctx context.Context, m Mandate) (string, error)
	// Charge debits a saved mandate; the outcome comes back later as a ChargeSucceeded or
	// ChargeFailed event...
	Charge(ctx context.Context, c Charge) (string, error)

	CancelSubscriptionAt(ctx context.Context, subscriptionRef string, at, now time.Time) error
	PauseSubscription(ctx context.Context, subscriptionRef string, resumesAt time.Time) error
	ResumeSubscription(ctx context.Context, subscriptionRef string) error

	// ParseWebhook checks that a notification comes from the provider and reads it...
	ParseWebhook(payload []byte, header http.Header, now time.Time) (Event, error)
}

// Platform is a provider whose boxes each bring their own account, connected to the platform's
// (Stripe Connect): the money lands on the box's account, and the app acts for a box through
// ForAccount. A box opens its account on the provider's onboarding pages.
type Platform interface {
	Provider
	// IsPlatform tells whether the provider is the platform itself, whose boxes connect accounts.
	IsPlatform() bool
	ForAccount(account string) Provider
	OpenAccount(ctx context.Context, owner AccountOwner) (string, error)
	// OnboardingURL is the provider's page where the box tells who it is and where its money goes;
	// the page sends it back to returnURL, or to refreshURL once the link has expired.
	OnboardingURL(ctx context.Context, account, refreshURL, returnURL string) (string, error)
	// AccountReady tells whether the provider lets the account take payments yet.
	AccountReady(ctx context.Context, account string) (bool, error)
}

// AccountOwner is the box an account is opened for.
type AccountOwner struct {
	BoxID int64
	Name  string
	Email string
}

type Customer struct {
	UserID  int64
	Email   string
	Name    string
	Phone   string
	Address string
	Zip     string
	City    string
}

// Checkout pays a subscription (SubscriptionID) or a single payment of the box, such as a class
// bought online (PaymentID)...
type Checkout struct {
	CustomerRef    string
	SubscriptionID int64
	PaymentID      int64
	Label          string
	AmountCents    int64
	Recurring      bool
	SetupFeeCents  int64
	// DiscountCents comes off the first charge only (a promo code)...
	DiscountCents int64
	// BillingAnchor, when set, moves the monthly charge to that day (the 1st of next month), the
	// days until then being charged pro rata...
	BillingAnchor *time.Time
	SuccessURL    string
	CancelURL     string
}

type Mandate struct {
	CustomerRef string
	IBAN        string
	Holder      string
	Email       string
	IP          string
	UserAgent   string
}

type Charge struct {
	CustomerRef string
	MandateRef  string
	PaymentID   int64
	AmountCents int64
	Label       string
	// Attempt names this try at debiting the payment: a call repeated with the same attempt debits
	// once, a new attempt (after a refusal) debits again.
	Attempt string
}

type EventKind string

const (
	// CheckoutCompleted: the member paid on the checkout page...
	CheckoutCompleted EventKind = "checkout_completed"
	// InvoicePaid and InvoiceFailed: a month of a provider's subscription...
	InvoicePaid   EventKind = "invoice_paid"
	InvoiceFailed EventKind = "invoice_failed"
	// SubscriptionEnded: the provider stopped a subscription...
	SubscriptionEnded EventKind = "subscription_ended"
	// ChargeSucceeded and ChargeFailed: a debit asked with Charge...
	ChargeSucceeded EventKind = "charge_succeeded"
	ChargeFailed    EventKind = "charge_failed"
	// AccountUpdated: a box's connected account changed, AccountReady says whether it takes
	// payments...
	AccountUpdated EventKind = "account_updated"
	// Ignored: a notification the app has nothing to do with...
	Ignored EventKind = "ignored"
)

// Event is a provider's notification, in the app's terms. SubscriptionID and PaymentID are the
// app's own ids, which the provider was given when the checkout or the charge was created...
type Event struct {
	ID string
	// Account is the box's connected account the event happened on, for a platform.
	Account         string
	AccountReady    bool
	Kind            EventKind
	Type            string // the provider's own name for it, for the logs
	SubscriptionID  int64
	PaymentID       int64
	SubscriptionRef string // the provider's subscription, once a checkout created one
	Reference       string // the provider's reference of the money movement
	AmountCents     int64
	FailureReason   string
}

// Offline is the app without an online payment provider: payment links open the demo page, and
// IBANs are only kept for the box's own SEPA files...
type Offline struct{}

func (Offline) Name() string  { return "" }
func (Offline) Label() string { return "Démo" }
func (Offline) Enabled() bool { return false }

func (Offline) CreateCustomer(context.Context, Customer) (string, error) { return "", ErrDisabled }
func (Offline) CheckoutURL(context.Context, Checkout) (string, error)    { return "", ErrDisabled }
func (Offline) SaveMandate(context.Context, Mandate) (string, error)     { return "", ErrDisabled }
func (Offline) Charge(context.Context, Charge) (string, error)           { return "", ErrDisabled }
func (Offline) CancelSubscriptionAt(context.Context, string, time.Time, time.Time) error {
	return ErrDisabled
}
func (Offline) PauseSubscription(context.Context, string, time.Time) error { return ErrDisabled }
func (Offline) ResumeSubscription(context.Context, string) error           { return ErrDisabled }
func (Offline) ParseWebhook([]byte, http.Header, time.Time) (Event, error) {
	return Event{}, ErrDisabled
}
