package database

import (
	"log"

	"gorm.io/gorm"
)

// RunMigrations is DEPRECATED — schema is now managed by golang-migrate SQL files
// in backend/migrations/. Use cmd/migrate to apply migrations.
// This function only enables PostGIS extension for convenience.
func RunMigrations(db *gorm.DB) error {
	log.Println("Enabling PostGIS extension (schema managed by golang-migrate)...")
	_ = db.Exec("CREATE EXTENSION IF NOT EXISTS postgis;").Error
	_ = db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error
	return nil
}
