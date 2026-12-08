package migrations

import "gorm.io/gorm"

const premiumCheckoutRecoverySQL = `
ALTER TABLE premium_checkout_attempts ADD COLUMN payer_email text NOT NULL DEFAULT '';
`

func addPremiumCheckoutRecovery(db *gorm.DB) error { return db.Exec(premiumCheckoutRecoverySQL).Error }
