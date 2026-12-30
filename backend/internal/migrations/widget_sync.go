package migrations

import (
	"crypto/sha256"
	"fmt"
	"gorm.io/gorm"
)

const widgetSyncSQL = `
CREATE TABLE widget_revisions (
 user_id bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 revision bigint NOT NULL DEFAULT 1,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE widget_devices (
 id bigserial PRIMARY KEY,
 installation_id varchar(80) NOT NULL UNIQUE,
 user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 platform text NOT NULL CHECK (platform IN ('android','ios','ios_widget')),
 token_hash varchar(64) NOT NULL UNIQUE,
 expires_at timestamptz NOT NULL,
 push_token text NOT NULL DEFAULT '',
 push_environment text NOT NULL DEFAULT 'production' CHECK (push_environment IN ('production','sandbox')),
 delivered_revision bigint NOT NULL DEFAULT 0,
 next_attempt_at timestamptz NOT NULL DEFAULT now(),
 lease_until timestamptz,
 attempts integer NOT NULL DEFAULT 0,
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX widget_devices_user ON widget_devices(user_id);
CREATE INDEX widget_devices_pending ON widget_devices(next_attempt_at) WHERE push_token <> '';
CREATE FUNCTION enqueue_widget_refresh() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_id bigint;
BEGIN
 IF TG_TABLE_NAME = 'expense_payment_splits' THEN
  IF TG_OP = 'DELETE' THEN SELECT user_id INTO owner_id FROM expenses WHERE id = OLD.expense_id;
  ELSE SELECT user_id INTO owner_id FROM expenses WHERE id = NEW.expense_id; END IF;
 ELSIF TG_TABLE_NAME = 'users' THEN owner_id := NEW.id;
 ELSIF TG_OP = 'DELETE' THEN owner_id := OLD.user_id;
 ELSE owner_id := NEW.user_id; END IF;
 IF owner_id IS NOT NULL AND EXISTS (SELECT 1 FROM users WHERE id = owner_id) THEN
  INSERT INTO widget_revisions(user_id) VALUES(owner_id)
  ON CONFLICT (user_id) DO UPDATE SET revision = widget_revisions.revision + 1, updated_at = now();
 END IF;
 RETURN NULL;
END $$;
DO $$ DECLARE table_name text; BEGIN
 FOREACH table_name IN ARRAY ARRAY['expenses','expense_payment_splits','incomes','categories',
 'user_balance_preferences','premium_courtesies','premium_subscriptions','premium_google_play_purchases'] LOOP
  EXECUTE format('CREATE TRIGGER widget_refresh AFTER INSERT OR UPDATE OR DELETE ON %I FOR EACH ROW EXECUTE FUNCTION enqueue_widget_refresh()', table_name);
 END LOOP;
END $$;
CREATE TRIGGER widget_access_refresh AFTER UPDATE OF role, access_blocked ON users FOR EACH ROW
 WHEN (OLD.role IS DISTINCT FROM NEW.role OR OLD.access_blocked IS DISTINCT FROM NEW.access_blocked)
 EXECUTE FUNCTION enqueue_widget_refresh();
`

func widgetSyncChecksum() string      { return fmt.Sprintf("%x", sha256.Sum256([]byte(widgetSyncSQL))) }
func addWidgetSync(db *gorm.DB) error { return db.Exec(widgetSyncSQL).Error }
