package premium

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"gorm.io/gorm"
)

var providerIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func validProviderID(id string) bool { return providerIDPattern.MatchString(id) }

func addBillingMonths(start time.Time, months int) time.Time {
	year, month, day := start.Date()
	last := time.Date(year, month+time.Month(months)+1, 0, 0, 0, 0, 0, start.Location())
	return time.Date(last.Year(), last.Month(), min(day, last.Day()), start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), start.Location())
}

func (mp mercadoPago) reconcileSubscription(db *gorm.DB, providerID string, invoice *providerInvoice, payment *providerPayment) error {
	var provider providerSubscription
	if !validProviderID(providerID) {
		return errInvalidProviderData
	}
	if err := mp.request(db.Statement.Context, http.MethodGet, "/preapproval/"+providerID, nil, &provider); err != nil {
		return err
	}
	if provider.ID != providerID {
		return errInvalidProviderData
	}
	var attempt billingAttempt
	if err := db.Take(&attempt, "id = ?", provider.Reference).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, attempt.UserID); err != nil {
			return err
		}
		if err := tx.Take(&attempt, "id = ?", attempt.ID).Error; err != nil {
			return err
		}
		if attempt.Status == "failed" {
			return nil
		}
		if err := applyProviderSubscription(tx, &attempt, provider); err != nil {
			return err
		}
		if invoice != nil && payment != nil {
			if err := recordInvoice(tx, attempt, *invoice, *payment); err != nil {
				return err
			}
		}
		return projectSubscription(tx, attempt.UserID)
	})
}

func (mp mercadoPago) reconcileInvoice(db *gorm.DB, id int64) error {
	var invoice providerInvoice
	if err := mp.request(db.Statement.Context, http.MethodGet, "/authorized_payments/"+strconv.FormatInt(id, 10), nil, &invoice); err != nil {
		return err
	}
	if invoice.ID != id || invoice.Payment.ID < 0 {
		return errInvalidProviderData
	}
	if invoice.Payment.ID == 0 {
		// An invoice can be scheduled before the provider creates its payment.
		return mp.reconcileSubscription(db, invoice.SubscriptionID, nil, nil)
	}
	return mp.reconcileInvoicePayment(db, invoice)
}

func (mp mercadoPago) reconcileInvoicePayment(db *gorm.DB, invoice providerInvoice) error {
	var payment providerPayment
	path := "/v1/payments/" + strconv.FormatInt(invoice.Payment.ID, 10)
	if err := mp.request(db.Statement.Context, http.MethodGet, path, nil, &payment); err != nil {
		return err
	}
	if payment.ID != invoice.Payment.ID {
		return errInvalidProviderData
	}
	return mp.reconcileSubscription(db, invoice.SubscriptionID, &invoice, &payment)
}

func (mp mercadoPago) reconcilePayment(db *gorm.DB, id int64) error {
	// Refunds and chargebacks arrive as updates to the payment. Re-read the
	// linked invoice, but also track an invoice already stored locally in case
	// the provider search index hasn't caught up with the payment update yet.
	var known billingInvoice
	err := db.Take(&known, "payment_id = ?", id).Error
	if err == nil {
		return mp.reconcileInvoice(db, known.ID)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	var page struct{ Results []providerInvoice }
	query := url.Values{"payment_id": {strconv.FormatInt(id, 10)}, "limit": {"10"}}
	if err := mp.request(db.Statement.Context, http.MethodGet, "/authorized_payments/search?"+query.Encode(), nil, &page); err != nil {
		return err
	}
	for _, invoice := range page.Results {
		if invoice.ID > 0 && invoice.Payment.ID == id {
			return mp.reconcileInvoice(db, invoice.ID)
		}
	}
	return nil
}

func recordInvoice(tx *gorm.DB, attempt billingAttempt, invoice providerInvoice, payment providerPayment) error {
	if attempt.ProviderID == nil || invoice.SubscriptionID != *attempt.ProviderID || invoice.ID <= 0 || payment.ID <= 0 || invoice.DebitDate.IsZero() ||
		invoice.Currency != "BRL" || payment.Currency != "BRL" || !exactAmount(invoice.Amount, attempt.AmountCents) || !exactAmount(payment.Amount, attempt.AmountCents) {
		return errInvalidProviderData
	}
	status := payment.Status
	if status == "approved" {
		if payment.ApprovedAt.IsZero() || payment.ModifiedAt.IsZero() {
			return errInvalidProviderData
		}
		if payment.Refunded != "" && !exactAmount(payment.Refunded, 0) {
			status = "refunded"
		}
	}
	modified := payment.ModifiedAt
	if invoice.ModifiedAt.After(modified) {
		modified = invoice.ModifiedAt
	}
	if modified.IsZero() || status == "" {
		return errInvalidProviderData
	}
	return tx.Exec(`INSERT INTO premium_billing_invoices
		(id, checkout_id, payment_id, status, provider_updated_at, period_start, period_end)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET payment_id = excluded.payment_id, status = excluded.status,
		  provider_updated_at = excluded.provider_updated_at, period_start = excluded.period_start, period_end = excluded.period_end
		WHERE premium_billing_invoices.checkout_id = excluded.checkout_id AND
		 (premium_billing_invoices.provider_updated_at < excluded.provider_updated_at OR
		  (premium_billing_invoices.provider_updated_at = excluded.provider_updated_at AND
		   premium_billing_invoices.status = 'approved' AND excluded.status IN ('refunded', 'charged_back')))`,
		invoice.ID, attempt.ID, payment.ID, status, modified, invoice.DebitDate, addBillingMonths(invoice.DebitDate, findPlan(attempt.Plan).Months)).Error
}

type paidPeriod struct {
	CheckoutID string
	Start, End time.Time
}

func applicablePeriod(periods []paidPeriod, now time.Time) *paidPeriod {
	var best *paidPeriod
	for i := 0; i < len(periods); i++ {
		current := periods[i]
		for i+1 < len(periods) && !periods[i+1].Start.After(current.End) {
			i++
			if periods[i].End.After(current.End) {
				current.End = periods[i].End
				current.CheckoutID = periods[i].CheckoutID
			}
		}
		if current.Start.After(now) {
			// Keep an already confirmed future cycle with its start boundary.
			// An expired interval would otherwise hide it until another event arrives.
			best = &current
			break
		}
		best = &current
		if now.Before(current.End) {
			break
		}
	}
	return best
}

func projectSubscription(tx *gorm.DB, userID uint) error {
	var now time.Time
	if err := tx.Raw("SELECT statement_timestamp()").Scan(&now).Error; err != nil {
		return err
	}
	subscription, err := billingSubscriptionAt(tx, userID, now)
	if err != nil || subscription == nil {
		return err
	}
	return tx.Exec(`INSERT INTO premium_subscriptions (user_id, plan, provider, status, paid_from, paid_until)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (user_id) DO UPDATE SET plan = excluded.plan,
		provider = excluded.provider, status = excluded.status, paid_from = excluded.paid_from, paid_until = excluded.paid_until`,
		userID, subscription.Plan, subscription.Provider, subscription.Status, subscription.PaidFrom, subscription.PaidUntil).Error
}

func billingSubscriptionAt(db *gorm.DB, userID uint, now time.Time) (*Subscription, error) {
	var periods []paidPeriod
	if err := db.Raw(`SELECT i.checkout_id, i.period_start AS "start", i.period_end AS "end"
		FROM premium_billing_invoices i JOIN premium_checkout_attempts a ON a.id = i.checkout_id
		WHERE a.user_id = ? AND i.status = 'approved' ORDER BY i.period_start, i.period_end, i.id`, userID).Scan(&periods).Error; err != nil {
		return nil, err
	}
	attempt := &billingAttempt{}
	err := db.Where("user_id = ? AND provider_id IS NOT NULL", userID).Order("created_at DESC, id DESC").Take(attempt).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var start, end *time.Time
	if period := applicablePeriod(periods, now); period != nil {
		start, end = &period.Start, &period.End
		if period.CheckoutID != attempt.ID && !now.Before(period.Start) && now.Before(period.End) {
			attempt = &billingAttempt{}
			if err := db.Take(attempt, "id = ?", period.CheckoutID).Error; err != nil {
				return nil, err
			}
		}
	}
	status := attempt.Status
	if status == "active" || status == "pending" {
		var invoice billingInvoice
		err := db.Where("checkout_id = ?", attempt.ID).Order("period_start DESC, provider_updated_at DESC").Take(&invoice).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		switch invoice.Status {
		case "rejected", "refunded", "charged_back":
			status = invoice.Status
		}
	}
	return &Subscription{Plan: attempt.Plan, Provider: mercadoPagoProvider, Status: status, PaidFrom: start, PaidUntil: end}, nil
}
