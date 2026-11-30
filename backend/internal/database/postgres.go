package database

import (
	"fmt"
	"log"
	"time"

	"github.com/kazi/delivery-platform/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectPostgres(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Dhaka",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode,
	)

	// GORM logging configuration based on environment
	logLevel := logger.Warn
	if cfg.AppEnv == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// High-scale connection pool tuning
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get generic database object: %w", err)
	}

	// Connection pool tuning (sized for 2 vCPU VPS behind PgBouncer)
	maxOpen := 30
	if cfg.AppEnv == "production" {
		maxOpen = 30 // 2 vCPU: (2 * 2 * 4) + 1 ≈ 17, rounded up with headroom
	}
	sqlDB.SetMaxOpenConns(maxOpen)
	// Maximum idle connections
	sqlDB.SetMaxIdleConns(10)
	// Lifetime before recycling connections
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	// Idle timeout
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)

	log.Println("✅ PostgreSQL database connected successfully with connection pooling")
	return db, nil
}
