package migrations

import "gorm.io/gorm"

const premiumBillingSQL = `
CREATE TABLE premium_checkout_attempts (
    id text PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan text NOT NULL CHECK (plan IN ('monthly', 'yearly')),
    amount_cents bigint NOT NULL CHECK (amount_cents > 0),
    origin text NOT NULL CHECK (origin IN ('home', 'summary', 'profile', 'profile-edit', 'profile-help', 'categories', 'reports', 'installments', 'patrimony', 'expenses', 'salary')),
    open_assistant boolean NOT NULL DEFAULT false,
    channel text NOT NULL CHECK (channel IN ('web', 'pwa')),
    status text NOT NULL CHECK (status IN ('creating', 'pending', 'active', 'paused', 'canceled', 'failed')),
    provider_id text UNIQUE,
    provider_version bigint NOT NULL DEFAULT 0,
    checkout_url text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX idx_premium_checkout_history ON premium_checkout_attempts (user_id, created_at DESC, id);
CREATE UNIQUE INDEX idx_premium_checkout_open ON premium_checkout_attempts (user_id)
    WHERE status IN ('creating', 'pending', 'active', 'paused');

CREATE TABLE premium_billing_invoices (
    id bigint PRIMARY KEY,
    checkout_id text NOT NULL REFERENCES premium_checkout_attempts(id) ON DELETE CASCADE,
    payment_id bigint NOT NULL UNIQUE,
    status text NOT NULL,
    provider_updated_at timestamptz NOT NULL,
    period_start timestamptz NOT NULL,
    period_end timestamptz NOT NULL CHECK (period_end > period_start)
);

CREATE INDEX idx_premium_billing_invoice_checkout ON premium_billing_invoices (checkout_id);
`

func addPremiumBilling(db *gorm.DB) error { return db.Exec(premiumBillingSQL).Error }
