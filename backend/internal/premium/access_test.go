package premium

import (
	"testing"
	"time"
)

func TestResolveAccess(t *testing.T) {
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	paid := &Subscription{PaidFrom: &start, PaidUntil: &end, Status: "active"}
	canceled := &Subscription{PaidFrom: &start, PaidUntil: &end, Status: "canceled"}
	for _, tc := range []struct {
		name, role, source string
		courtesy           bool
		subscription       *Subscription
		at                 time.Time
	}{
		{name: "free", role: "user", source: "free", at: start},
		{name: "legacy role alone", role: "premium", source: "free", at: start},
		{name: "admin without subscription", role: "admin", source: "admin", at: start},
		{name: "courtesy without expiry", role: "user", source: "courtesy", courtesy: true, at: end.AddDate(12, 0, 0)},
		{name: "payment pending", role: "user", source: "free", subscription: &Subscription{Status: "pending"}, at: start},
		{name: "before paid period", role: "user", source: "free", subscription: paid, at: start.Add(-time.Second)},
		{name: "paid period starts", role: "user", source: "subscription", subscription: paid, at: start},
		{name: "paid period ends", role: "user", source: "free", subscription: paid, at: end},
		{name: "canceled renewal keeps paid time", role: "user", source: "subscription", subscription: canceled, at: start},
		{name: "courtesy with subscription", role: "premium", source: "courtesy", courtesy: true, subscription: paid, at: start},
		{name: "courtesy after expiry", role: "premium", source: "courtesy", courtesy: true, subscription: paid, at: end},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access := resolveAccess(tc.role, tc.courtesy, tc.subscription, tc.at)
			if access.Source != tc.source || access.HasAccess != (tc.source != "free") ||
				access.CourtesyActive != tc.courtesy || access.Subscription != tc.subscription {
				t.Fatalf("unexpected access: %+v", access)
			}
		})
	}
}
