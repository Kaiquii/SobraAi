package premium

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"gorm.io/gorm"
)

const checkoutRecoveryDelay = 30 * time.Second

func (mp mercadoPago) recoverCheckout(db *gorm.DB, attempt *billingAttempt, accountEmail string) error {
	if attempt.Status != "creating" || time.Since(attempt.CreatedAt) < checkoutRecoveryDelay {
		return nil
	}
	email := attempt.PayerEmail
	if email == "" {
		email = accountEmail // Older reservations did not persist the payer email.
	}
	if email == "" {
		return nil
	}
	lookupContext, cancel := context.WithTimeout(db.Statement.Context, 5*time.Second)
	defer cancel()
	provider, err := mp.findCheckout(lookupContext, email, attempt.ID)
	if err != nil {
		// An unavailable or incomplete search is not evidence of absence.
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, attempt.UserID); err != nil {
			return err
		}
		if err := tx.Take(attempt, "id = ?", attempt.ID).Error; err != nil {
			return err
		}
		if attempt.Status != "creating" {
			return nil
		}
		if provider == nil {
			// No link was ever issued for a reservation without a provider ID.
			// Keep the closed reference so delayed events cannot reattach it.
			return failCheckout(tx, attempt)
		}
		if err := applyProviderSubscription(tx, attempt, *provider); err != nil {
			return err
		}
		return projectSubscription(tx, attempt.UserID)
	})
}

func (mp mercadoPago) findCheckout(ctx context.Context, email, reference string) (*providerSubscription, error) {
	query := url.Values{"payer_email": {email}, "limit": {"20"}}
	var providerID string
	for offset := 0; ; {
		var page struct {
			Paging  *struct{ Offset, Limit, Total int }
			Results []struct {
				ID        string
				Reference json.RawMessage `json:"external_reference"`
			}
		}
		query.Set("offset", strconv.Itoa(offset))
		if err := mp.request(ctx, http.MethodGet, "/preapproval/search?"+query.Encode(), nil, &page); err != nil {
			return nil, err
		}
		end := offset + len(page.Results)
		if page.Paging == nil || page.Results == nil || page.Paging.Offset != offset ||
			len(page.Results) > page.Paging.Limit || end > page.Paging.Total || (end == offset && end < page.Paging.Total) {
			return nil, errInvalidProviderData
		}
		for _, candidate := range page.Results {
			var candidateReference string
			if json.Unmarshal(candidate.Reference, &candidateReference) != nil || candidateReference != reference {
				continue
			}
			if !validProviderID(candidate.ID) || (providerID != "" && providerID != candidate.ID) {
				return nil, errInvalidProviderData
			}
			providerID = candidate.ID
		}
		if end == page.Paging.Total {
			break
		}
		offset = end
	}
	if providerID == "" {
		return nil, nil
	}
	var provider providerSubscription
	if err := mp.request(ctx, http.MethodGet, "/preapproval/"+providerID, nil, &provider); err != nil {
		return nil, err
	}
	if provider.ID != providerID || provider.Reference != reference {
		return nil, errInvalidProviderData
	}
	return &provider, nil
}
