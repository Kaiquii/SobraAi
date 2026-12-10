package premium

import (
	"time"

	"gorm.io/gorm"
)

type Access struct {
	HasAccess      bool          `json:"has_access"`
	Source         string        `json:"source"`
	CourtesyActive bool          `json:"courtesy_active"`
	Subscription   *Subscription `json:"subscription"`
}

type Subscription struct {
	Plan      string     `json:"plan"`
	Provider  string     `json:"provider"`
	Status    string     `json:"status"`
	PaidFrom  *time.Time `json:"paid_from"`
	PaidUntil *time.Time `json:"paid_until"`
}

func (s *Subscription) paidAt(now time.Time) bool {
	return s != nil && s.PaidFrom != nil && s.PaidUntil != nil &&
		!now.Before(*s.PaidFrom) && now.Before(*s.PaidUntil)
}

func resolveAccess(role string, courtesy bool, subscription *Subscription, now time.Time) Access {
	access := Access{HasAccess: true, CourtesyActive: courtesy, Subscription: subscription}
	switch {
	case role == "admin":
		access.Source = "admin"
	case courtesy:
		access.Source = "courtesy"
	case subscription.paidAt(now):
		access.Source = "subscription"
	default:
		access.HasAccess = false
		access.Source = "free"
	}
	return access
}

func LoadAccess(db *gorm.DB, userID uint) (Access, error) {
	var record struct {
		Role           string
		CourtesyActive bool
		Subscription   Subscription `gorm:"embedded"`
		Now            time.Time
	}
	result := db.Raw(`
		SELECT u.role, statement_timestamp() AS now, s.plan, s.provider, s.status, s.paid_from, s.paid_until,
		       EXISTS (SELECT 1 FROM premium_courtesies c WHERE c.user_id = u.id AND c.revoked_at IS NULL) AS courtesy_active
		FROM users u
		LEFT JOIN premium_subscriptions s ON s.user_id = u.id
		WHERE u.id = ?`, userID).Scan(&record)
	if result.Error != nil {
		return Access{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Access{}, gorm.ErrRecordNotFound
	}
	var subscription *Subscription
	if record.Subscription.Plan != "" {
		subscription = &record.Subscription
		if subscription.Provider == mercadoPagoProvider && subscription.PaidUntil != nil &&
			!record.Now.Before(*subscription.PaidUntil) {
			// A disjoint approved interval can start after the projection expires
			// without any new provider event. Reuse the same interval calculation.
			current, err := billingSubscriptionAt(db, userID, record.Now)
			if err != nil {
				return Access{}, err
			}
			if current.paidAt(record.Now) {
				subscription = current
			}
		}
	}
	playSubscription, err := googlePlaySubscription(db, userID, record.Now)
	if err != nil {
		return Access{}, err
	}
	if playSubscription != nil && (subscription == nil ||
		(!subscription.paidAt(record.Now) && (playSubscription.paidAt(record.Now) || playSubscription.Status != "expired"))) {
		subscription = playSubscription
	}
	return resolveAccess(record.Role, record.CourtesyActive, subscription, record.Now), nil
}
