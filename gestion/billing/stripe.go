package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// Stripe is the Provider for Stripe: Checkout pages, SEPA mandates and PaymentIntents, and
// subscriptions billed every month...
type Stripe struct {
	Key           string
	WebhookSecret string
	Currency      string
	// Connect makes Key the platform's: each box connects its own Stripe account, and Account is
	// the box the calls are made for (the Stripe-Account header).
	Connect bool
	Account string
}

var _ Platform = Stripe{}

func (s Stripe) Name() string  { return "stripe" }
func (s Stripe) Label() string { return "Stripe" }
func (s Stripe) Enabled() bool { return s.Key != "" }

func (s Stripe) IsPlatform() bool { return s.Connect && s.Account == "" }

func (s Stripe) ForAccount(account string) Provider {
	s.Account = account
	return s
}

// OpenAccount opens a Standard account: the box owns it, sees it in its own Stripe dashboard, and
// pays Stripe's fees itself.
func (s Stripe) OpenAccount(ctx context.Context, owner AccountOwner) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := s.post(ctx, "/v1/accounts", url.Values{
		"type":                   {"standard"},
		"country":                {"FR"},
		"email":                  {owner.Email},
		"business_profile[name]": {owner.Name},
		"metadata[box_id]":       {strconv.FormatInt(owner.BoxID, 10)},
	}, &out, "account-box-"+strconv.FormatInt(owner.BoxID, 10))
	return out.ID, err
}

func (s Stripe) OnboardingURL(ctx context.Context, account, refreshURL, returnURL string) (string, error) {
	var out struct {
		URL string `json:"url"`
	}
	platform := s
	platform.Account = ""
	err := platform.post(ctx, "/v1/account_links", url.Values{
		"account":     {account},
		"refresh_url": {refreshURL},
		"return_url":  {returnURL},
		"type":        {"account_onboarding"},
	}, &out, "")
	return out.URL, err
}

func (s Stripe) AccountReady(ctx context.Context, account string) (bool, error) {
	var out struct {
		ChargesEnabled bool `json:"charges_enabled"`
	}
	platform := s
	platform.Account = ""
	err := platform.call(ctx, "GET", "/v1/accounts/"+account, nil, &out, "")
	return out.ChargesEnabled, err
}

func (s Stripe) CreateCustomer(ctx context.Context, c Customer) (string, error) {
	form := url.Values{
		"email":                {c.Email},
		"name":                 {c.Name},
		"phone":                {c.Phone},
		"address[line1]":       {c.Address},
		"address[postal_code]": {c.Zip},
		"address[city]":        {c.City},
		"address[country]":     {"FR"},
		"metadata[user_id]":    {strconv.FormatInt(c.UserID, 10)},
		"preferred_locales[]":  {"fr"},
	}
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, s.post(ctx, "/v1/customers", form, &out, "")
}

func (s Stripe) CheckoutURL(ctx context.Context, c Checkout) (string, error) {
	form := url.Values{
		"customer":                               {c.CustomerRef},
		"success_url":                            {c.SuccessURL},
		"cancel_url":                             {c.CancelURL},
		"payment_method_types[]":                 {"card", "sepa_debit"},
		"locale":                                 {"fr"},
		"line_items[0][quantity]":                {"1"},
		"line_items[0][price_data][currency]":    {s.currency()},
		"line_items[0][price_data][unit_amount]": {strconv.FormatInt(c.AmountCents, 10)},
		"line_items[0][price_data][product_data][name]": {c.Label},
	}
	if c.PaymentID != 0 {
		// A class bought online is booked once paid: a SEPA debit would only settle days later...
		form.Set("payment_method_types[]", "card")
		form.Set("mode", "payment")
		form.Set("payment_intent_data[metadata][payment_id]", strconv.FormatInt(c.PaymentID, 10))
	} else {
		ref := strconv.FormatInt(c.SubscriptionID, 10)
		form.Set("metadata[subscription_id]", ref)
		if c.Recurring {
			form.Set("mode", "subscription")
			form.Set("line_items[0][price_data][recurring][interval]", "month")
			form.Set("subscription_data[metadata][subscription_id]", ref)
			if c.BillingAnchor != nil {
				form.Set("subscription_data[billing_cycle_anchor]", strconv.FormatInt(c.BillingAnchor.Unix(), 10))
				form.Set("subscription_data[proration_behavior]", "create_prorations")
			}
		} else {
			form.Set("mode", "payment")
			form.Set("payment_intent_data[metadata][subscription_id]", ref)
		}
	}
	if c.SetupFeeCents > 0 {
		form.Set("line_items[1][quantity]", "1")
		form.Set("line_items[1][price_data][currency]", s.currency())
		form.Set("line_items[1][price_data][unit_amount]", strconv.FormatInt(c.SetupFeeCents, 10))
		form.Set("line_items[1][price_data][product_data][name]", "Frais d'inscription")
	}
	if c.DiscountCents > 0 {
		// Stripe takes a discount as a coupon, used once: on the first payment or the first month...
		var coupon struct {
			ID string `json:"id"`
		}
		if err := s.post(ctx, "/v1/coupons", url.Values{
			"amount_off": {strconv.FormatInt(c.DiscountCents, 10)}, "currency": {s.currency()},
			"duration": {"once"}, "max_redemptions": {"1"}, "name": {"Code promo"},
		}, &coupon, ""); err != nil {
			return "", err
		}
		form.Set("discounts[0][coupon]", coupon.ID)
	}
	var out struct {
		URL string `json:"url"`
	}
	return out.URL, s.post(ctx, "/v1/checkout/sessions", form, &out, "")
}

// SaveMandate registers an IBAN typed in at the front desk as the member's default payment
// method, with the mandate the member signed on paper...
func (s Stripe) SaveMandate(ctx context.Context, m Mandate) (string, error) {
	form := url.Values{
		"customer":                              {m.CustomerRef},
		"confirm":                               {"true"},
		"usage":                                 {"off_session"},
		"payment_method_types[]":                {"sepa_debit"},
		"payment_method_data[type]":             {"sepa_debit"},
		"payment_method_data[sepa_debit][iban]": {m.IBAN},
		"payment_method_data[billing_details][name]":  {m.Holder},
		"payment_method_data[billing_details][email]": {m.Email},
		"mandate_data[customer_acceptance][type]":     {"offline"},
	}
	var out struct {
		PaymentMethod string `json:"payment_method"`
	}
	if err := s.post(ctx, "/v1/setup_intents", form, &out, ""); err != nil {
		return "", err
	}
	err := s.post(ctx, "/v1/customers/"+m.CustomerRef, url.Values{"invoice_settings[default_payment_method]": {out.PaymentMethod}}, nil, "")
	return out.PaymentMethod, err
}

// Charge debits the saved SEPA mandate; the same attempt is never debited twice, even when the
// call is retried...
func (s Stripe) Charge(ctx context.Context, c Charge) (string, error) {
	ref := strconv.FormatInt(c.PaymentID, 10)
	form := url.Values{
		"amount":                 {strconv.FormatInt(c.AmountCents, 10)},
		"currency":               {s.currency()},
		"customer":               {c.CustomerRef},
		"payment_method":         {c.MandateRef},
		"payment_method_types[]": {"sepa_debit"},
		"confirm":                {"true"},
		"off_session":            {"true"},
		"description":            {c.Label},
		"metadata[payment_id]":   {ref},
	}
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, s.post(ctx, "/v1/payment_intents", form, &out, "payment-"+ref+"-"+c.Attempt)
}

// CancelSubscriptionAt stops a subscription at at, the end of the member's last day, so the months
// due until then are still collected; a moment already past stops it at once...
func (s Stripe) CancelSubscriptionAt(ctx context.Context, id string, at, now time.Time) error {
	if !at.After(now) {
		return s.call(ctx, "DELETE", "/v1/subscriptions/"+id, nil, nil, "")
	}
	return s.post(ctx, "/v1/subscriptions/"+id, url.Values{
		"cancel_at":          {strconv.FormatInt(at.Unix(), 10)},
		"proration_behavior": {"none"},
	}, nil, "")
}

// PauseSubscription voids the invoices until resumesAt, when Stripe charges again on its own...
func (s Stripe) PauseSubscription(ctx context.Context, id string, resumesAt time.Time) error {
	return s.post(ctx, "/v1/subscriptions/"+id, url.Values{
		"pause_collection[behavior]":   {"void"},
		"pause_collection[resumes_at]": {strconv.FormatInt(resumesAt.Unix(), 10)},
	}, nil, "")
}

func (s Stripe) ResumeSubscription(ctx context.Context, id string) error {
	return s.post(ctx, "/v1/subscriptions/"+id, url.Values{"pause_collection": {""}}, nil, "")
}

type stripeEvent struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Account string `json:"account"`
	Data    struct {
		Object stripeObject `json:"object"`
	} `json:"data"`
}

type stripeObject struct {
	ID                  string            `json:"id"`
	Subscription        string            `json:"subscription"`
	AmountPaid          int64             `json:"amount_paid"`
	AmountDue           int64             `json:"amount_due"`
	AmountTotal         int64             `json:"amount_total"`
	Amount              int64             `json:"amount"`
	ChargesEnabled      bool              `json:"charges_enabled"`
	Metadata            map[string]string `json:"metadata"`
	SubscriptionDetails struct {
		Metadata map[string]string `json:"metadata"`
	} `json:"subscription_details"`
	Parent struct {
		SubscriptionDetails struct {
			Metadata map[string]string `json:"metadata"`
		} `json:"subscription_details"`
	} `json:"parent"`
	LastFinalizationError *struct {
		Message string `json:"message"`
	} `json:"last_finalization_error"`
	LastPaymentError *struct {
		Message string `json:"message"`
	} `json:"last_payment_error"`
}

func (o stripeObject) metadata(key string) int64 {
	for _, m := range []map[string]string{o.Metadata, o.SubscriptionDetails.Metadata, o.Parent.SubscriptionDetails.Metadata} {
		if id, err := strconv.ParseInt(m[key], 10, 64); err == nil {
			return id
		}
	}
	return 0
}

func (s Stripe) ParseWebhook(payload []byte, header http.Header, now time.Time) (Event, error) {
	if err := s.verify(payload, header.Get("Stripe-Signature"), now); err != nil {
		return Event{}, err
	}
	var raw stripeEvent
	if err := json.Unmarshal(payload, &raw); err != nil {
		return Event{}, fmt.Errorf("notification Stripe illisible : %w", err)
	}
	obj := raw.Data.Object
	event := Event{ID: raw.ID, Account: raw.Account, Type: raw.Type, Kind: Ignored, Reference: obj.ID,
		SubscriptionID: obj.metadata("subscription_id"), PaymentID: obj.metadata("payment_id")}

	switch raw.Type {
	case "checkout.session.completed":
		event.Kind, event.SubscriptionRef, event.AmountCents = CheckoutCompleted, obj.Subscription, obj.AmountTotal
		// A checkout that started a subscription is paid through its first invoice...
		if obj.Subscription != "" {
			event.Reference, event.AmountCents = "", 0
		}
	case "invoice.paid":
		event.Kind, event.AmountCents = InvoicePaid, obj.AmountPaid
	case "invoice.payment_failed":
		event.Kind, event.AmountCents, event.FailureReason = InvoiceFailed, obj.AmountDue, "Paiement refusé"
		if obj.LastFinalizationError != nil {
			event.FailureReason = obj.LastFinalizationError.Message
		}
	case "account.updated":
		event.Kind, event.AccountReady = AccountUpdated, obj.ChargesEnabled
		if event.Account == "" {
			event.Account = obj.ID
		}
	case "customer.subscription.deleted":
		event.Kind = SubscriptionEnded
	// Only the debits asked with Charge carry a payment_id: those of Checkout are followed above...
	case "payment_intent.succeeded":
		if event.PaymentID != 0 {
			event.Kind, event.AmountCents = ChargeSucceeded, obj.Amount
		}
	case "payment_intent.payment_failed":
		if event.PaymentID != 0 {
			event.Kind, event.AmountCents, event.FailureReason = ChargeFailed, obj.Amount, "Prélèvement refusé"
			if obj.LastPaymentError != nil {
				event.FailureReason = obj.LastPaymentError.Message
			}
		}
	}
	return event, nil
}

func (s Stripe) verify(payload []byte, header string, now time.Time) error {
	if s.WebhookSecret == "" {
		return errors.New("STRIPE_WEBHOOK_SECRET manquant")
	}
	var timestamp string
	var signatures []string
	for _, part := range strings.Split(header, ",") {
		k, v, _ := strings.Cut(part, "=")
		switch k {
		case "t":
			timestamp = v
		case "v1":
			signatures = append(signatures, v)
		}
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("signature Stripe illisible")
	}
	if now.Sub(time.Unix(ts, 0)).Abs() > 5*time.Minute {
		return errors.New("signature Stripe expirée")
	}
	mac := hmac.New(sha256.New, []byte(s.WebhookSecret))
	mac.Write([]byte(timestamp + "." + string(payload)))
	expected := hex.EncodeToString(mac.Sum(nil))
	for _, sig := range signatures {
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return nil
		}
	}
	return errors.New("signature Stripe invalide")
}

func (s Stripe) currency() string {
	if s.Currency == "" {
		return "eur"
	}
	return strings.ToLower(s.Currency)
}

func (s Stripe) post(ctx context.Context, path string, form url.Values, out any, idempotencyKey string) error {
	return s.call(ctx, "POST", path, form, out, idempotencyKey)
}

func (s Stripe) call(ctx context.Context, method, path string, form url.Values, out any, idempotencyKey string) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	req := httpclient.Token(s.Key).AcceptJSON().Timeout(20 * time.Second)
	if idempotencyKey != "" {
		req = req.Header("Idempotency-Key", idempotencyKey)
	}
	if s.Account != "" {
		req = req.Header("Stripe-Account", s.Account)
	}
	if form != nil {
		req = req.Form(form)
	}
	var (
		res *httpclient.Response
		err error
	)
	switch method {
	case "DELETE":
		res, err = req.Delete(ctx, "https://api.stripe.com"+path)
	case "GET":
		res, err = req.Get(ctx, "https://api.stripe.com"+path)
	default:
		res, err = req.Post(ctx, "https://api.stripe.com"+path)
	}
	if err != nil {
		return fmt.Errorf("stripe: %w", err)
	}
	if !res.Successful() {
		var failure struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal([]byte(res.Text()), &failure)
		return fmt.Errorf("stripe (%d) : %s", res.Status, cmp(failure.Error.Message, res.Text()))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal([]byte(res.Text()), out)
}

func cmp(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
