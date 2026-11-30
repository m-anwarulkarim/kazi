// Command convert-images walks every image URL in the database, re-encodes the
// image as WebP through imageproc, uploads the .webp copy next to the original
// and rewrites the URL.  By default it only prints what it would do (dry-run);
// pass -apply to actually write.
//
// Usage:
//
//	go run ./cmd/convert-images                 # dry-run
//	go run ./cmd/convert-images -apply          # live run
//	go run ./cmd/convert-images -apply -workers 4
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/storage"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	apply := flag.Bool("apply", false, "actually convert and rewrite (default: dry-run)")
	workers := flag.Int("workers", 2, "parallel conversion workers")
	flag.Parse()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Dhaka",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode,
	)
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	s3, err := storage.NewS3Client(cfg)
	if err != nil {
		log.Fatalf("s3: %v", err)
	}

	prefix := cfg.StorageURL // e.g. https://kazi.areabazar.com/media
	if prefix == "" {
		log.Fatal("STORAGE_PUBLIC_URL is empty")
	}

	// 1. Discover all text/varchar columns that could hold image URLs.
	type colRef struct {
		Table, Column, DataType string
	}
	var cols []colRef
	db.Raw(`
		SELECT table_name, column_name, data_type
		FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND data_type IN ('text', 'character varying')
		ORDER BY table_name, column_name
	`).Scan(&cols)

	// Also find text[] and jsonb columns
	var arrayCols []colRef
	db.Raw(`
		SELECT table_name, column_name, data_type
		FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND (data_type = 'ARRAY' OR data_type = 'jsonb')
		ORDER BY table_name, column_name
	`).Scan(&arrayCols)

	// 2. For each text column, find rows with our storage prefix and a non-.webp extension.
	type hit struct {
		Table, Column, PK string
		OldURL             string
	}
	var hits []hit

	for _, c := range cols {
		// Find the PK column
		var pkCol string
		db.Raw(`
			SELECT a.attname FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = ?::regclass AND i.indisprimary
			LIMIT 1`, c.Table).Scan(&pkCol)
		if pkCol == "" {
			continue
		}

		var rows []struct {
			PK  string `gorm:"column:pk"`
			URL string `gorm:"column:url"`
		}
		q := fmt.Sprintf(`
			SELECT %s::text AS pk, %s AS url
			FROM %s
			WHERE %s LIKE ? AND %s NOT LIKE '%%' || '.webp'`,
			pkCol, c.Column, c.Table, c.Column, c.Column)
		db.Raw(q, prefix+"%").Scan(&rows)

		for _, r := range rows {
			hits = append(hits, hit{Table: c.Table, Column: c.Column, PK: r.PK, OldURL: r.URL})
		}
	}

	// For array columns: find URLs inside text[] arrays
	for _, c := range arrayCols {
		if c.DataType != "ARRAY" {
			continue // skip jsonb for now, handle separately if needed
		}
		var pkCol string
		db.Raw(`
			SELECT a.attname FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = ?::regclass AND i.indisprimary
			LIMIT 1`, c.Table).Scan(&pkCol)
		if pkCol == "" {
			continue
		}
		// Arrays handled via UPDATE with array_replace below
		var pks []string
		q := fmt.Sprintf(`
			SELECT DISTINCT %s::text FROM %s
			WHERE EXISTS (
				SELECT 1 FROM unnest(%s) u(v)
				WHERE v LIKE ? AND v NOT LIKE '%%' || '.webp'
			)`, pkCol, c.Table, c.Column)
		db.Raw(q, prefix+"%").Scan(&pks)
		for _, pk := range pks {
			hits = append(hits, hit{Table: c.Table, Column: c.Column, PK: pk, OldURL: "__array__"})
		}
	}

	log.Printf("Found %d image references to convert", len(hits))
	if len(hits) == 0 {
		return
	}

	if !*apply {
		for _, h := range hits {
			fmt.Printf("[dry-run] %s.%s pk=%s url=%s\n", h.Table, h.Column, h.PK, h.OldURL)
		}
		fmt.Printf("\nTotal: %d references. Run with -apply to convert.\n", len(hits))
		return
	}

	// 3. Convert in parallel
	type job struct {
		hit
	}
	ch := make(chan job, len(hits))
	for _, h := range hits {
		ch <- job{h}
	}
	close(ch)

	var converted, failed, skipped atomic.Int64
	var mu sync.Mutex
	urlCache := map[string]string{} // oldURL -> newURL

	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				if j.OldURL == "__array__" {
					// Array columns: handled below
					skipped.Add(1)
					continue
				}
				ctx := context.Background()

				// Check cache
				mu.Lock()
				if newURL, ok := urlCache[j.OldURL]; ok {
					mu.Unlock()
					// Already converted, just update DB
					updateSingle(db, j.Table, j.Column, j.PK, j.OldURL, newURL)
					converted.Add(1)
					continue
				}
				mu.Unlock()

				// Extract object path from URL
				objPath := strings.TrimPrefix(j.OldURL, prefix+"/")
				if objPath == j.OldURL {
					log.Printf("SKIP: URL doesn't match prefix: %s", j.OldURL)
					skipped.Add(1)
					continue
				}

				// Already .webp
				if strings.HasSuffix(strings.ToLower(objPath), ".webp") {
					skipped.Add(1)
					continue
				}

				// Download
				data, err := s3.Download(ctx, objPath)
				if err != nil {
					log.Printf("FAIL download %s: %v", objPath, err)
					failed.Add(1)
					continue
				}

				// Guess folder from path
				folder := "general"
				if idx := strings.Index(objPath, "/"); idx > 0 {
					folder = objPath[:idx]
				}

				// Convert
				result, err := imageproc.ToWebP(data, imageproc.PresetFor(folder))
				if err != nil {
					log.Printf("FAIL convert %s: %v", objPath, err)
					failed.Add(1)
					continue
				}

				// Upload .webp version
				newObjPath := strings.TrimSuffix(objPath, extOf(objPath)) + ".webp"
				newURL, err := s3.Upload(ctx, newObjPath, bytes.NewReader(result.Data), int64(len(result.Data)), imageproc.ContentTypeOut)
				if err != nil {
					log.Printf("FAIL upload %s: %v", newObjPath, err)
					failed.Add(1)
					continue
				}

				// Cache
				mu.Lock()
				urlCache[j.OldURL] = newURL
				mu.Unlock()

				// Update DB
				updateSingle(db, j.Table, j.Column, j.PK, j.OldURL, newURL)
				converted.Add(1)

				savedKB := (len(data) - len(result.Data)) / 1024
				log.Printf("OK %s → %s (saved %dKB)", objPath, newObjPath, savedKB)
			}
		}()
	}
	wg.Wait()

	// 4. Handle array columns: replace old URLs in arrays
	for _, h := range hits {
		if h.OldURL != "__array__" {
			continue
		}
		// For each cached conversion, do array_replace
		mu.Lock()
		cache := make(map[string]string, len(urlCache))
		for k, v := range urlCache {
			cache[k] = v
		}
		mu.Unlock()

		for oldURL, newURL := range cache {
			var pkCol string
			db.Raw(`
				SELECT a.attname FROM pg_index i
				JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
				WHERE i.indrelid = ?::regclass AND i.indisprimary
				LIMIT 1`, h.Table).Scan(&pkCol)
			if pkCol == "" {
				continue
			}
			db.Exec(fmt.Sprintf(`
				UPDATE %s SET %s = array_replace(%s, ?, ?)
				WHERE %s::text = ?`, h.Table, h.Column, h.Column, pkCol),
				oldURL, newURL, h.PK)
		}
	}

	log.Printf("Done. converted=%d failed=%d skipped=%d", converted.Load(), failed.Load(), skipped.Load())
}

func updateSingle(db *gorm.DB, table, column, pk, oldURL, newURL string) {
	var pkCol string
	db.Raw(`
		SELECT a.attname FROM pg_index i
		JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
		WHERE i.indrelid = ?::regclass AND i.indisprimary
		LIMIT 1`, table).Scan(&pkCol)
	if pkCol == "" {
		return
	}
	db.Exec(fmt.Sprintf("UPDATE %s SET %s = ? WHERE %s::text = ?", table, column, pkCol), newURL, pk)
}

func extOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' {
			break
		}
	}
	return ""
}
