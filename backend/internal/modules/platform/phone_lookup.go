package platform

import (
	"log"

	"gorm.io/gorm"
)

// EnsurePhoneLookupIndexes mirrors migration 000127. A store (or customer) is found by the phone number it
// was called from, so the lookup must be an index hit even when numbers are saved as "01712-345678" or
// "+88 01712 345678": the second index is on the digits only.
func EnsurePhoneLookupIndexes(db *gorm.DB) {
	if db == nil {
		return
	}
	for _, stmt := range []string{
		`CREATE INDEX IF NOT EXISTS idx_merchants_phone ON merchants (phone) WHERE phone IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_merchants_phone_digits ON merchants ((regexp_replace(phone, '[^0-9]', '', 'g'))) WHERE phone IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_users_phone_digits ON users ((regexp_replace(phone, '[^0-9]', '', 'g'))) WHERE phone IS NOT NULL`,
	} {
		if err := db.Exec(stmt).Error; err != nil {
			log.Printf("[phone] ensure index: %v", err)
		}
	}
}
