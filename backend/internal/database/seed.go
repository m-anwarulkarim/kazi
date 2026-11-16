package database

import (
	"log"

	"gorm.io/gorm"
)

// SeedDatabase is DEPRECATED — seed data should be managed via SQL seed files
// in backend/migrations/ or a dedicated seed SQL script.
func SeedDatabase(db *gorm.DB) error {
	log.Println("Seed skipped (managed by SQL migration files now)")
	return nil
}
