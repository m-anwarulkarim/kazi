package restaurant

import (
	"sync"
	"log"
	"regexp"
	"strings"

	"gorm.io/gorm"
)

var isoCountryRe = regexp.MustCompile(`^[A-Z]{2}$`)

// EnsureProductOriginSchema mirrors migration 000126 (optional country of origin on products).

var productOriginSchemaOnce sync.Once

func EnsureProductOriginSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		productOriginSchemaOnce.Do(func() {
if err := db.Exec(`ALTER TABLE products ADD COLUMN IF NOT EXISTS country_of_origin VARCHAR(2)`).Error; err != nil {
		log.Printf("[products] ensure country_of_origin: %v", err)
	}

	})
}


// normalizeCountryOfOrigin turns user input into an ISO 3166-1 alpha-2 code, or nil to clear the field.
func normalizeCountryOfOrigin(raw string) (*string, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	if v == "" {
		return nil, nil
	}
	if !isoCountryRe.MatchString(v) {
		return nil, restoFixUserErrCode(400, "invalid_country_of_origin", "Country of origin must be a 2-letter country code")
	}
	return &v, nil
}
