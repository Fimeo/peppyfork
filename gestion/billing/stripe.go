// Package billing talks to Stripe: customers, checkout links, SEPA mandates and webhooks.
package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

var ErrDisabled = errors.New("Stripe n'est pas configuré (STRIPE_SECRET_KEY) : l'app fonctionne en mode démo")

type Stripe struct {
	Key           string
	WebhookSecret string
	Currency      string
}

func (s Stripe) Enabled() bool { return s.Key != "" }

func (s Stripe) IsTestMode() bool { return strings.HasPrefix(s.Key, "sk_test_") }

type Customer struct {
	Email   string
	Name    string
	Phone   string
	Address string
	Zip     string
	City    string
}

func (s Stripe) CreateCustomer(ctx context.Context, c Customer, userID int64) (string, error) {
	form := url.Values{
		"email":                {c.Email},
		"name":                 {c.Name},
		"phone":                {c.Phone},
		"address[line1]":       {c.Address},
		"address[postal_code]": {c.Zip},
		"address[city]":        {c.City},
		"address[country]":     {"FR"},
		"metadata[user_id]":    {strconv.FormatInt(userID, 10)},
		"preferred_locales[]":  {"fr"},
	}
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, s.post(ctx, "/v1/customers", form, &out)
}

type Checkout struct {
	CustomerID     string
	SubscriptionID int64
	Label          string
	AmountCents    int64
	Recurring      bool
	SetupFeeCents  int64
	SuccessURL     string
	CancelURL      string
}

// CheckoutURL opens a Stripe Checkout page where the member pays by card or SEPA debit...
func (s Stripe) CheckoutURL(ctx context.Context, c Checkout) (string, error) {
	ref := strconv.FormatInt(c.SubscriptionID, 10)
	form := url.Values{
		"customer":                                      {c.CustomerID},
		"success_url":                                   {c.SuccessURL},
		"cancel_url":                                    {c.CancelURL},
		"payment_method_types[]":                        {"card", "sepa_debit"},
		"locale":                                        {"fr"},
		"metadata[subscription_id]":                     {ref},
		"line_items[0][quantity]":                       {"1"},
		"line_items[0][price_data][currency]":           {s.currency()},
		"line_items[0][price_data][unit_amount]":        {strconv.FormatInt(c.AmountCents, 10)},
		"line_items[0][price_data][product_data][name]": {c.Label},
	}
	if c.Recurring {
		form.Set("mode", "subscription")
		form.Set("line_items[0][price_data][recurring][interval]", "month")
		form.Set("subscription_data[metadata][subscription_id]", ref)
	} else {
		form.Set("mode", "payment")
		form.Set("payment_intent_data[metadata][subscription_id]", ref)
	}
	if c.SetupFeeCents > 0 {
		form.Set("line_items[1][quantity]", "1")
		form.Set("line_items[1][price_data][currency]", s.currency())
		form.Set("line_items[1][price_data][unit_amount]", strconv.FormatInt(c.SetupFeeCents, 10))
		form.Set("line_items[1][price_data][product_data][name]", "Frais d'inscription")
	}
	var out struct {
		URL string `json:"url"`
	}
	return out.URL, s.post(ctx, "/v1/checkout/sessions", form, &out)
}

type Mandate struct {
	CustomerID string
	IBAN       string
	Holder     string
	Email      string
	IP         string
	UserAgent  string
}

// AttachSEPA registers an IBAN typed in at the front desk as the member's default payment
// method, with a mandate the member signed on paper...
func (s Stripe) AttachSEPA(ctx context.Context, m Mandate) (string, error) {
	form := url.Values{
		"customer":                              {m.CustomerID},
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
	if err := s.post(ctx, "/v1/setup_intents", form, &out); err != nil {
		return "", err
	}
	err := s.post(ctx, "/v1/customers/"+m.CustomerID, url.Values{"invoice_settings[default_payment_method]": {out.PaymentMethod}}, nil)
	return out.PaymentMethod, err
}

// StartSubscription bills a membership every month on the member's saved payment method...
func (s Stripe) StartSubscription(ctx context.Context, customerID, label string, amountCents int64, subscriptionID int64) (string, error) {
	var product struct {
		ID string `json:"id"`
	}
	if err := s.post(ctx, "/v1/products", url.Values{"name": {label}}, &product); err != nil {
		return "", err
	}
	form := url.Values{
		"customer":                                  {customerID},
		"items[0][price_data][currency]":            {s.currency()},
		"items[0][price_data][product]":             {product.ID},
		"items[0][price_data][unit_amount]":         {strconv.FormatInt(amountCents, 10)},
		"items[0][price_data][recurring][interval]": {"month"},
		"metadata[subscription_id]":                 {strconv.FormatInt(subscriptionID, 10)},
	}
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, s.post(ctx, "/v1/subscriptions", form, &out)
}

func (s Stripe) CancelSubscription(ctx context.Context, id string) error {
	return s.call(ctx, "DELETE", "/v1/subscriptions/"+id, nil, nil)
}

// VerifyWebhook checks the Stripe-Signature header against the endpoint's secret...
func (s Stripe) VerifyWebhook(payload []byte, header string, now time.Time) error {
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

func (s Stripe) post(ctx context.Context, path string, form url.Values, out any) error {
	return s.call(ctx, "POST", path, form, out)
}

func (s Stripe) call(ctx context.Context, method, path string, form url.Values, out any) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	req := httpclient.Token(s.Key).AcceptJSON().Timeout(20 * time.Second)
	if form != nil {
		req = req.Form(form)
	}
	var (
		res *httpclient.Response
		err error
	)
	if method == "DELETE" {
		res, err = req.Delete(ctx, "https://api.stripe.com"+path)
	} else {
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
		return fmt.Errorf("stripe (%d) : %s", res.Status, cmpOr(failure.Error.Message, res.Text()))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal([]byte(res.Text()), out)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
