package premium

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"gorm.io/gorm"
)

type billingPlan struct {
	ID          string `json:"id"`
	AmountCents int64  `json:"amount_cents"`
	Months      int    `json:"months"`
	Currency    string `json:"currency"`
}

const checkoutReuseWindow = 30 * time.Minute

var billingPlans = []billingPlan{
	{ID: "monthly", AmountCents: 1490, Months: 1, Currency: "BRL"},
	{ID: "yearly", AmountCents: 14990, Months: 12, Currency: "BRL"},
}

func findPlan(id string) billingPlan {
	for _, plan := range billingPlans {
		if plan.ID == id {
			return plan
		}
	}
	return billingPlan{}
}

var (
	errBillingConflict     = errors.New("Ja existe uma assinatura ou compra em andamento nesta conta")
	errCheckoutCreating    = errors.New("A criacao do checkout aguarda confirmacao do Mercado Pago")
	errInvalidProviderData = errors.New("Os dados da assinatura no Mercado Pago divergem da compra")
)

type billingAttempt struct {
	ID              string    `gorm:"primaryKey" json:"id"`
	UserID          uint      `json:"-"`
	Plan            string    `json:"plan"`
	AmountCents     int64     `json:"-"`
	Origin          string    `json:"origin"`
	OpenAssistant   bool      `json:"open_assistant"`
	Channel         string    `json:"channel"`
	Status          string    `json:"status"`
	ProviderID      *string   `json:"-"`
	ProviderVersion int64     `json:"-"`
	CheckoutURL     string    `json:"checkout_url,omitempty"`
	PayerEmail      string    `json:"-"`
	CreatedAt       time.Time `gorm:"->" json:"-"`
}

func (billingAttempt) TableName() string { return "premium_checkout_attempts" }

type checkoutResult struct {
	Attempt billingAttempt `json:"checkout"`
	State   string         `json:"state"`
	Access  Access         `json:"access"`
}

type billingInvoice struct {
	ID                int64 `gorm:"primaryKey"`
	CheckoutID        string
	PaymentID         int64
	Status            string
	ProviderUpdatedAt time.Time
	PeriodStart       time.Time
	PeriodEnd         time.Time
}

func (billingInvoice) TableName() string { return "premium_billing_invoices" }

func lockBillingUser(tx *gorm.DB, userID uint) error {
	var id uint
	result := tx.Raw("SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Scan(&id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func recentCheckout(db *gorm.DB, userID uint) (*billingAttempt, error) {
	var attempt billingAttempt
	err := db.Where("user_id = ?", userID).Order("created_at DESC, id DESC").Take(&attempt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &attempt, err
}

func readCheckoutResult(db *gorm.DB, attempt billingAttempt) (checkoutResult, error) {
	result := checkoutResult{Attempt: attempt}
	access, err := LoadAccess(db, attempt.UserID)
	if err != nil {
		return result, err
	}
	result.Access = access
	var paid bool
	if err := db.Raw(`SELECT EXISTS (SELECT 1 FROM premium_billing_invoices
		WHERE checkout_id = ? AND status = 'approved' AND period_start <= statement_timestamp()
		AND period_end > statement_timestamp())`, attempt.ID).Scan(&paid).Error; err != nil {
		return result, err
	}
	result.State = "pending"
	switch {
	case paid && access.HasAccess:
		result.State = "confirmed"
	case result.Attempt.Status == "canceled" || result.Attempt.Status == "failed":
		result.State = result.Attempt.Status
	default:
		var latest billingInvoice
		err := db.Where("checkout_id = ?", attempt.ID).Order("period_start DESC, provider_updated_at DESC").Take(&latest).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return result, err
		}
		if latest.Status == "rejected" || latest.Status == "refunded" || latest.Status == "charged_back" {
			result.State = latest.Status
		}
	}
	return result, nil
}

type checkoutOrigin struct {
	Origin        string `json:"origin" binding:"required,oneof=home summary profile profile-edit profile-help categories reports installments patrimony expenses salary"`
	OpenAssistant bool   `json:"open_assistant"`
	Channel       string `json:"channel" binding:"required,oneof=web pwa"`
}

type checkoutRequest struct {
	Plan string `json:"plan" binding:"required,oneof=monthly yearly"`
	checkoutOrigin
}

func updateCheckoutOrigin(db *gorm.DB, attempt *billingAttempt, origin checkoutOrigin) error {
	attempt.Origin, attempt.OpenAssistant, attempt.Channel = origin.Origin, origin.OpenAssistant, origin.Channel
	return db.Model(attempt).Updates(map[string]any{
		"origin": attempt.Origin, "open_assistant": attempt.OpenAssistant, "channel": attempt.Channel,
	}).Error
}

func (mp mercadoPago) startCheckout(db *gorm.DB, userID uint, email string, request checkoutRequest) (billingAttempt, error) {
	plan := findPlan(request.Plan)
	var attempt billingAttempt
	var created, checkoutBlocked bool
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, userID); err != nil {
			return err
		}
		access, err := LoadAccess(tx, userID)
		if err != nil {
			return err
		}
		if access.HasAccess {
			return errBillingConflict
		}
		playOpen, err := googlePlayPurchaseOpen(tx, userID)
		if err != nil {
			return err
		}
		if playOpen {
			return errBillingConflict
		}
		var open billingAttempt
		err = tx.Where("user_id = ? AND status IN ?", userID, []string{"creating", "pending", "active", "paused"}).Take(&open).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
		case err != nil:
			return err
		case open.Status == "creating":
			return errCheckoutCreating
		case open.Status != "pending":
			return errBillingConflict
		case open.Plan == plan.ID && time.Since(open.CreatedAt) < checkoutReuseWindow && safeCheckoutURL(open.CheckoutURL):
			attempt = open
			return updateCheckoutOrigin(tx, &attempt, request.checkoutOrigin)
		default:
			if err := mp.closeUnusedCheckout(tx, &open); err != nil {
				return err
			}
			if open.Status != "canceled" {
				checkoutBlocked = true
				return nil
			}
		}
		var key [16]byte
		rand.Read(key[:])
		attempt = billingAttempt{
			ID: hex.EncodeToString(key[:]), UserID: userID, Plan: plan.ID, AmountCents: plan.AmountCents,
			Origin: request.Origin, OpenAssistant: request.OpenAssistant, Channel: request.Channel, Status: "creating", PayerEmail: email,
		}
		created = true
		return tx.Create(&attempt).Error
	})
	if checkoutBlocked && err == nil {
		return attempt, errBillingConflict
	}
	if err != nil || !created {
		return attempt, err
	}

	var creationError error
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, userID); err != nil {
			return err
		}
		if err := tx.Take(&attempt, "id = ?", attempt.ID).Error; err != nil {
			return err
		}
		if attempt.Status != "creating" {
			return nil
		}
		var provider providerSubscription
		creationError = mp.request(tx.Statement.Context, http.MethodPost, "/preapproval", map[string]any{
			"reason": "SobraAí Premium " + map[string]string{"monthly": "mensal", "yearly": "anual"}[plan.ID],
			"status": "pending", "external_reference": attempt.ID, "payer_email": email,
			"back_url": mp.webOrigin + "/premium/retorno?compra=" + url.QueryEscape(attempt.ID),
			"auto_recurring": providerRecurrence{
				Frequency: plan.Months, Unit: "months", Currency: plan.Currency,
				Amount: json.Number(fmt.Sprintf("%d.%02d", plan.AmountCents/100, plan.AmountCents%100)),
			},
		}, &provider)
		if creationError != nil {
			var status providerStatusError
			if errors.As(creationError, &status) && (status == 400 || status == 401 || status == 403 || status == 422) {
				return failCheckout(tx, &attempt)
			}
			return errCheckoutCreating
		}
		if err := applyProviderSubscription(tx, &attempt, provider); err != nil {
			return err
		}
		return projectSubscription(tx, userID)
	})
	if err != nil {
		return attempt, err
	}
	return attempt, creationError
}

func (mp mercadoPago) closeUnusedCheckout(tx *gorm.DB, attempt *billingAttempt) error {
	if attempt.ProviderID == nil || !validProviderID(*attempt.ProviderID) {
		return errCheckoutCreating
	}
	hasInvoice, err := mp.checkoutHasInvoices(tx, attempt)
	if err != nil {
		return err
	}
	var provider providerSubscription
	if err := mp.request(tx.Statement.Context, http.MethodGet, "/preapproval/"+*attempt.ProviderID, nil, &provider); err != nil {
		return err
	}
	if provider.Version < attempt.ProviderVersion {
		return errInvalidProviderData
	}
	status, err := resultStatus(provider.Status)
	if err != nil {
		return errInvalidProviderData
	}
	if hasInvoice && (status == "pending" || status == "canceled") {
		return errBillingConflict
	}
	if err := applyProviderSubscription(tx, attempt, provider); err != nil {
		return err
	}
	if attempt.Status == "pending" {
		if err := mp.cancelProviderCheckout(tx, attempt); err != nil {
			return err
		}
	} else if err := projectSubscription(tx, attempt.UserID); err != nil {
		return err
	}
	if attempt.Status == "canceled" {
		hasInvoice, err = mp.checkoutHasInvoices(tx, attempt)
		if err != nil {
			return err
		}
		if hasInvoice {
			return errBillingConflict
		}
	}
	return nil
}

func (mp mercadoPago) checkoutHasInvoices(tx *gorm.DB, attempt *billingAttempt) (bool, error) {
	var localInvoice bool
	if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM premium_billing_invoices WHERE checkout_id = ?)", attempt.ID).Scan(&localInvoice).Error; err != nil {
		return false, err
	}
	var invoices struct {
		Paging  *struct{ Total *int }
		Results []json.RawMessage
	}
	query := url.Values{"preapproval_id": {*attempt.ProviderID}, "limit": {"1"}}
	if err := mp.request(tx.Statement.Context, http.MethodGet, "/authorized_payments/search?"+query.Encode(), nil, &invoices); err != nil {
		return false, err
	}
	if invoices.Paging == nil || invoices.Paging.Total == nil || *invoices.Paging.Total < 0 || invoices.Results == nil {
		return false, errInvalidProviderData
	}
	return localInvoice || *invoices.Paging.Total != 0 || len(invoices.Results) != 0, nil
}

func (mp mercadoPago) cancelProviderCheckout(tx *gorm.DB, attempt *billingAttempt) error {
	if attempt.ProviderID == nil || !validProviderID(*attempt.ProviderID) {
		return errCheckoutCreating
	}
	var provider providerSubscription
	if err := mp.request(tx.Statement.Context, http.MethodPut, "/preapproval/"+*attempt.ProviderID, map[string]string{"status": "cancelled"}, &provider); err != nil {
		return err
	}
	status, err := resultStatus(provider.Status)
	if err != nil || status != "canceled" {
		return errInvalidProviderData
	}
	if err := applyProviderSubscription(tx, attempt, provider); err != nil {
		return err
	}
	if attempt.Status != "canceled" {
		return errInvalidProviderData
	}
	return projectSubscription(tx, attempt.UserID)
}

func failCheckout(tx *gorm.DB, attempt *billingAttempt) error {
	attempt.Status, attempt.PayerEmail = "failed", ""
	return tx.Model(attempt).Updates(map[string]any{"status": attempt.Status, "payer_email": ""}).Error
}

func CanDeleteAccount(tx *gorm.DB, userID uint) (bool, error) {
	if err := lockBillingUser(tx, userID); err != nil {
		return false, err
	}
	var open bool
	err := tx.Raw(`SELECT EXISTS (SELECT 1 FROM premium_checkout_attempts
		WHERE user_id = ? AND status IN ('creating', 'pending', 'active', 'paused'))`, userID).Scan(&open).Error
	if err != nil || open {
		return false, err
	}
	playOpen, err := googlePlayPurchaseOpen(tx, userID)
	return !playOpen, err
}

func applyProviderSubscription(tx *gorm.DB, attempt *billingAttempt, provider providerSubscription) error {
	plan := findPlan(attempt.Plan)
	if !validProviderID(provider.ID) || provider.Reference != attempt.ID ||
		(attempt.ProviderID != nil && *attempt.ProviderID != provider.ID) ||
		provider.Recurrence.Frequency != plan.Months || provider.Recurrence.Unit != "months" ||
		provider.Recurrence.Currency != plan.Currency || !exactAmount(provider.Recurrence.Amount, attempt.AmountCents) {
		return errInvalidProviderData
	}
	status, err := resultStatus(provider.Status)
	if err != nil {
		return err
	}
	if provider.Version < attempt.ProviderVersion || (attempt.Status == "canceled" && status != "canceled") {
		return nil
	}
	if status == "pending" && !safeCheckoutURL(provider.Checkout) && !safeCheckoutURL(attempt.CheckoutURL) {
		return errInvalidProviderData
	}
	attempt.Status = status
	attempt.ProviderID = &provider.ID
	attempt.ProviderVersion = provider.Version
	attempt.PayerEmail = ""
	if status == "pending" && safeCheckoutURL(provider.Checkout) {
		attempt.CheckoutURL = provider.Checkout
	} else if status != "pending" {
		attempt.CheckoutURL = ""
	}
	return tx.Model(attempt).Updates(map[string]any{
		"status": attempt.Status, "provider_id": attempt.ProviderID,
		"provider_version": attempt.ProviderVersion, "checkout_url": attempt.CheckoutURL,
		"payer_email": "",
	}).Error
}
