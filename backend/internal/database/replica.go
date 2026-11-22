package database

import (
	"fmt"
	"log"
	"time"

	"github.com/kazi/delivery-platform/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

func SetupReadReplica(db *gorm.DB, cfg *config.Config) error {
	if cfg.DBReadHost == cfg.DBHost && cfg.DBReadPort == cfg.DBPort {
		log.Println("Read replica DSN same as primary — skipping dbresolver (single-node mode)")
		return nil
	}

	replicaDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Dhaka",
		cfg.DBReadHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBReadPort, cfg.DBSSLMode,
	)

	err := db.Use(dbresolver.Register(dbresolver.Config{
		Replicas: []gorm.Dialector{postgres.New(postgres.Config{
			DSN:                  replicaDSN,
			PreferSimpleProtocol: true,
		})},
		Policy: dbresolver.RandomPolicy{},
	}).
		SetConnMaxIdleTime(2 * time.Minute).
		SetConnMaxLifetime(5 * time.Minute).
		SetMaxIdleConns(20).
		SetMaxOpenConns(80))

	if err != nil {
		return fmt.Errorf("failed to setup read replica: %w", err)
	}

	log.Printf("Read replica configured: %s:%s", cfg.DBReadHost, cfg.DBReadPort)
	return nil
}
