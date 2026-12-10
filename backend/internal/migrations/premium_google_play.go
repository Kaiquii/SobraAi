package migrations

import (
	"crypto/sha256"
	"fmt"

	"gorm.io/gorm"
)

const googlePlaySQL = `
CREATE TABLE premium_google_play_purchases (
    account_reference text PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan text NOT NULL CHECK (plan IN ('monthly', 'yearly')),
    purchase_token text UNIQUE,
    status text NOT NULL DEFAULT 'creating',
    reserved_until timestamptz NOT NULL,
    paid_from timestamptz,
    paid_until timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((paid_from IS NULL AND paid_until IS NULL) OR
           (paid_from IS NOT NULL AND paid_until IS NOT NULL AND paid_from < paid_until))
);
CREATE INDEX idx_premium_google_play_user ON premium_google_play_purchases (user_id);
`

func googlePlayChecksum() string { return fmt.Sprintf("%x", sha256.Sum256([]byte(googlePlaySQL))) }

func addGooglePlayPurchases(db *gorm.DB) error { return db.Exec(googlePlaySQL).Error }
