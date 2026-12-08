package migrations

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestPremiumAccessMigrationChecksum(t *testing.T) {
	for _, migration := range sortedRegistry() {
		if migration.Version == 11 {
			if migration.Name != "add_premium_access" || migration.Checksum != fmt.Sprintf("%x", sha256.Sum256([]byte(premiumAccessSQL))) {
				t.Fatal("premium access migration SQL or checksum changed")
			}
			return
		}
	}
	t.Fatal("missing premium access migration")
}
