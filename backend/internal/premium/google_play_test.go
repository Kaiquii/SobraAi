package premium

import (
	"encoding/json"
	"testing"
	"time"
)

func TestGooglePlaySubscriptionState(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		providerState, status string
		entitled              bool
	}{
		{"PENDING", "pending", false},
		{"ACTIVE", "active", true},
		{"CANCELED", "canceled", true},
		{"IN_GRACE_PERIOD", "grace_period", true},
		{"PAUSED", "paused", false},
		{"ON_HOLD", "paused", false},
		{"EXPIRED", "expired", false},
		{"PENDING_PURCHASE_CANCELED", "expired", false},
	} {
		t.Run(tc.providerState, func(t *testing.T) {
			var purchase playPurchase
			if err := json.Unmarshal([]byte(`{"startTime":"2026-12-01T00:00:00Z","testPurchase":{},"lineItems":[{
				"productId":"premium","expiryTime":"2027-01-01T00:00:00Z","offerDetails":{"basePlanId":"monthly"}}]}`), &purchase); err != nil {
				t.Fatal(err)
			}
			purchase.State = "SUBSCRIPTION_STATE_" + tc.providerState
			subscription, err := purchase.subscription("monthly", true)
			if err != nil || subscription.Status != tc.status || subscription.paidAt(start.Add(time.Hour)) != tc.entitled {
				t.Fatalf("status %s, acesso %t, erro %v", subscription.Status, subscription.paidAt(start.Add(time.Hour)), err)
			}
			if subscription.paidAt(start.AddDate(0, 1, 0)) {
				t.Fatal("acesso mantido depois do período")
			}
			if _, err := purchase.subscription("monthly", false); err != errPlayPurchase {
				t.Fatal("uma compra de teste não deve ser aceita em produção")
			}
			if _, err := purchase.subscription("yearly", true); err != errPlayPurchase {
				t.Fatal("uma compra não pode confirmar outro plano")
			}
		})
	}
}
