package premium

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const mercadoPagoProvider = "mercado_pago"

type mercadoPago struct {
	token, secret, webOrigin string
}

func billingConfig() (mercadoPago, bool) {
	mp := mercadoPago{
		token:     strings.TrimSpace(os.Getenv("MERCADO_PAGO_ACCESS_TOKEN")),
		secret:    strings.TrimSpace(os.Getenv("MERCADO_PAGO_WEBHOOK_SECRET")),
		webOrigin: strings.TrimRight(strings.TrimSpace(os.Getenv("PREMIUM_WEB_ORIGIN")), "/"),
	}
	parsed, err := url.Parse(mp.webOrigin)
	return mp, mp.token != "" && mp.secret != "" && err == nil && parsed.Scheme == "https" &&
		parsed.Hostname() != "" && parsed.User == nil && parsed.Path == "" && parsed.RawQuery == "" && !parsed.ForceQuery && parsed.Fragment == "" && !strings.Contains(mp.webOrigin, "#")
}

func checkoutCreationEnabled() bool {
	value, set := os.LookupEnv("PREMIUM_CHECKOUT_ENABLED")
	return !set || strings.EqualFold(strings.TrimSpace(value), "true")
}

type providerStatusError int

func (e providerStatusError) Error() string { return fmt.Sprintf("Mercado Pago retornou HTTP %d", e) }

var providerClient = &http.Client{
	Timeout:       8 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
}

func (mp mercadoPago) request(ctx context.Context, method, path string, body any, target any) error {
	var input io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		input = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.mercadopago.com"+path, input)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+mp.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := providerClient.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return providerStatusError(response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(target)
}

type providerRecurrence struct {
	Frequency int         `json:"frequency"`
	Unit      string      `json:"frequency_type"`
	Amount    json.Number `json:"transaction_amount"`
	Currency  string      `json:"currency_id"`
}

type providerSubscription struct {
	ID         string             `json:"id"`
	Reference  string             `json:"external_reference"`
	Checkout   string             `json:"init_point"`
	Status     string             `json:"status"`
	Version    int64              `json:"version"`
	Recurrence providerRecurrence `json:"auto_recurring"`
}

type providerInvoice struct {
	ID             int64       `json:"id"`
	SubscriptionID string      `json:"preapproval_id"`
	DebitDate      time.Time   `json:"debit_date"`
	ModifiedAt     time.Time   `json:"last_modified"`
	Amount         json.Number `json:"transaction_amount"`
	Currency       string      `json:"currency_id"`
	Payment        struct {
		ID int64 `json:"id"`
	} `json:"payment"`
}

type providerPayment struct {
	ID         int64       `json:"id"`
	Status     string      `json:"status"`
	Currency   string      `json:"currency_id"`
	Amount     json.Number `json:"transaction_amount"`
	Refunded   json.Number `json:"transaction_amount_refunded"`
	ApprovedAt time.Time   `json:"date_approved"`
	ModifiedAt time.Time   `json:"date_last_updated"`
}

func exactAmount(amount json.Number, cents int64) bool {
	value, ok := new(big.Rat).SetString(string(amount))
	return ok && value.Cmp(big.NewRat(cents, 100)) == 0
}

func safeCheckoutURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" &&
		(u.Hostname() == "www.mercadopago.com.br" || u.Hostname() == "www.mercadopago.com" || u.Hostname() == "www.mercadopago.com.ar") &&
		(u.Path == "/subscriptions/checkout" || u.Path == "/subscriptions/checkout/")
}

func resultStatus(status string) (string, error) {
	switch status {
	case "authorized":
		return "active", nil
	case "pending", "paused":
		return status, nil
	case "cancelled", "canceled":
		return "canceled", nil
	default:
		return "", errors.New("estado da assinatura nao reconhecido")
	}
}
