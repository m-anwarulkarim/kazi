package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/kazi/delivery-platform/internal/config"
)

func main() {
	direction := flag.String("direction", "up", "Migration direction: up, down, steps, version, force")
	steps := flag.Int("steps", 0, "Number of steps for 'steps' direction")
	version := flag.Int("version", 0, "Version for 'force' direction")
	flag.Parse()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode,
	)

	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		log.Fatalf("Migration init failed: %v", err)
	}
	defer m.Close()

	switch *direction {
	case "up":
		log.Println("Running all pending migrations...")
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Migration UP failed: %v", err)
		}
		log.Println("All migrations applied successfully!")

	case "down":
		log.Println("Rolling back all migrations...")
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Migration DOWN failed: %v", err)
		}
		log.Println("All migrations rolled back!")

	case "steps":
		if *steps == 0 {
			log.Fatal("Please provide -steps flag (positive = up, negative = down)")
		}
		log.Printf("Migrating %d steps...\n", *steps)
		if err := m.Steps(*steps); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Migration STEPS failed: %v", err)
		}
		log.Println("Migration steps completed!")

	case "version":
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		fmt.Printf("Current version: %d, Dirty: %v\n", v, dirty)

	case "force":
		if *version == 0 {
			log.Fatal("Please provide -version flag")
		}
		log.Printf("Forcing version to %d...\n", *version)
		if err := m.Force(*version); err != nil {
			log.Fatalf("Force version failed: %v", err)
		}
		log.Println("Version forced successfully!")

	default:
		fmt.Println("Usage: migrate -direction [up|down|steps|version|force]")
		fmt.Println("  -direction up       Apply all pending migrations")
		fmt.Println("  -direction down     Rollback all migrations")
		fmt.Println("  -direction steps    Migrate N steps (-steps 1 or -steps -1)")
		fmt.Println("  -direction version  Show current migration version")
		fmt.Println("  -direction force    Force set version (-version 5)")
		os.Exit(1)
	}
}
