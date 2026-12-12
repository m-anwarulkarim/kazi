// Command seed-master-images generates clean studio WebP product photos for active
// master_products rows that do not yet have any images, using GeminiProvider.GenerateProductImage,
// imageproc.ToWebP (products preset), and storage.S3Client.Upload.
//
// It is strictly resumable: rows with existing images are skipped automatically.
//
// Usage:
//
//	./seed-master-images
//	./seed-master-images -workers 2 -pace 1500ms -vertical food
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/storage"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type masterItem struct {
	ID          uuid.UUID `gorm:"column:id"`
	SKU         string    `gorm:"column:sku"`
	Vertical    string    `gorm:"column:vertical"`
	Name        string    `gorm:"column:name"`
	Brand       string    `gorm:"column:brand"`
	Description string    `gorm:"column:description"`
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-")
	}
	if s == "" {
		return "item"
	}
	return s
}

func buildStudioPrompt(it masterItem) string {
	desc := strings.TrimSpace(it.Description)
	if len(desc) > 180 {
		desc = desc[:180]
	}
	brandPart := ""
	if b := strings.TrimSpace(it.Brand); b != "" && !strings.EqualFold(b, "House / Unbranded") && !strings.EqualFold(b, "Kazi Signature") {
		brandPart = fmt.Sprintf(" (%s style)", b)
	}

	switch strings.ToLower(strings.TrimSpace(it.Vertical)) {
	case "food":
		return fmt.Sprintf(
			"Commercial editorial food photography of %s. %s. Appetizing overhead 45-degree restaurant plating on warm matte ceramic tableware, soft natural daylight, vibrant fresh garnish, shallow depth of field, centered 1:1 square frame. Strictly NO text, NO watermarks, NO logos, NO labels.",
			it.Name, desc,
		)
	case "pharmacy":
		return fmt.Sprintf(
			"Clean medical e-commerce studio product photography of %s%s. %s. Crisp centered 1:1 product shot on a clean #F8FAFC light neutral studio background with soft natural contact shadow, sharp focus, realistic pharmaceutical packaging or device silhouette. Strictly NO gibberish text, NO watermarks, NO price tags.",
			it.Name, brandPart, desc,
		)
	case "grocery_mart":
		return fmt.Sprintf(
			"Crisp e-commerce grocery studio product photography of %s%s. %s. Centered 1:1 square composition on a clean #F8FAFC light neutral background with soft contact shadow, fresh vibrant lighting, high detail. Strictly NO gibberish text, NO watermarks, NO price stickers.",
			it.Name, brandPart, desc,
		)
	case "fashion":
		return fmt.Sprintf(
			"High-end minimalist fashion e-commerce studio product photography of %s. %s. Neatly styled flat-lay or ghost-mannequin centered 1:1 shot on a clean #F8FAFC light neutral studio background with soft diffused shadow, crisp fabric texture. Strictly NO text, NO watermarks, NO logos.",
			it.Name, desc,
		)
	default: // electronics, retail
		return fmt.Sprintf(
			"Modern minimalist e-commerce studio product photography of %s%s. %s. Centered 1:1 square hero shot on a clean #F8FAFC light neutral studio background with soft natural contact shadow, crisp industrial detail and reflections. Strictly NO gibberish text, NO watermarks, NO badges.",
			it.Name, brandPart, desc,
		)
	}
}

func isRetryableErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "503") ||
		strings.Contains(msg, "resource_exhausted") ||
		strings.Contains(msg, "unavailable") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "deadline exceeded")
}

func main() {
	workers := flag.Int("workers", 2, "concurrent image generation workers")
	pace := flag.Duration("pace", 1500*time.Millisecond, "minimum pacing delay between Gemini requests")
	vertical := flag.String("vertical", "", "optional vertical filter (food|grocery_mart|pharmacy|electronics|fashion|retail)")
	limit := flag.Int("limit", 0, "optional max number of items to process (0 = all)")
	dryRun := flag.Bool("dry-run", false, "print target items without calling Gemini or uploading")
	flag.Parse()

	if *workers < 1 {
		*workers = 1
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode,
	)
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	query := `
		SELECT id, COALESCE(sku, '') AS sku, vertical, name, COALESCE(brand, '') AS brand, COALESCE(description, '') AS description
		FROM master_products
		WHERE is_active = true
		  AND (images IS NULL OR array_length(images, 1) IS NULL)
	`
	var args []any
	if v := strings.TrimSpace(*vertical); v != "" {
		query += " AND vertical = ?"
		args = append(args, v)
	}
	query += " ORDER BY vertical, sku, created_at"
	if *limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", *limit)
	}

	var items []masterItem
	if err := db.Raw(query, args...).Scan(&items).Error; err != nil {
		log.Fatalf("query master_products: %v", err)
	}

	log.Printf("Found %d active master_products missing images", len(items))
	if len(items) == 0 {
		return
	}

	if *dryRun {
		for i, it := range items {
			log.Printf("[%d/%d] %s | %s | %s", i+1, len(items), it.Vertical, it.SKU, it.Name)
		}
		return
	}

	gp, err := aicore.NewGeminiProvider(cfg.GeminiAPIKey, "")
	if err != nil {
		log.Fatalf("gemini provider: %v", err)
	}

	s3, err := storage.NewS3Client(cfg)
	if err != nil {
		log.Fatalf("s3 client: %v", err)
	}

	preset := imageproc.PresetFor("products")
	jobs := make(chan masterItem, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)

	var paceMu sync.Mutex
	var lastCall time.Time
	waitPace := func() {
		paceMu.Lock()
		defer paceMu.Unlock()
		if !lastCall.IsZero() {
			if delta := *pace - time.Since(lastCall); delta > 0 {
				time.Sleep(delta)
			}
		}
		lastCall = time.Now()
	}

	var okCount, failCount atomic.Int64
	var wg sync.WaitGroup

	for w := 0; w < *workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for it := range jobs {
				prompt := buildStudioPrompt(it)
				var rawBytes []byte
				var modelUsed string
				var genErr error

				for attempt := 1; attempt <= 3; attempt++ {
					waitPace()
					ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
					rawBytes, modelUsed, genErr = gp.GenerateProductImage(ctx, prompt)
					cancel()
					if genErr == nil && len(rawBytes) > 0 {
						break
					}
					if !isRetryableErr(genErr) || attempt == 3 {
						break
					}
					backoff := time.Duration(attempt*3) * time.Second
					log.Printf("[w%d] retry %d/3 for %s (%s) after %v: %v", workerID, attempt, it.SKU, it.Name, backoff, genErr)
					time.Sleep(backoff)
				}

				if genErr != nil || len(rawBytes) == 0 {
					failCount.Add(1)
					log.Printf("[w%d] FAIL generate %s (%s): %v", workerID, it.SKU, it.Name, genErr)
					continue
				}

				webpRes, err := imageproc.ToWebP(rawBytes, preset)
				if err != nil {
					failCount.Add(1)
					log.Printf("[w%d] FAIL webp %s (%s): %v", workerID, it.SKU, it.Name, err)
					continue
				}

				filename := fmt.Sprintf("master-%s-%d%s", slugify(it.Name), time.Now().UnixNano(), imageproc.ExtOut)
				objPath := storage.ObjectPath("products", filename)

				upCtx, upCancel := context.WithTimeout(context.Background(), 20*time.Second)
				fileURL, err := s3.Upload(upCtx, objPath, bytes.NewReader(webpRes.Data), int64(len(webpRes.Data)), webpRes.ContentType())
				upCancel()
				if err != nil {
					failCount.Add(1)
					log.Printf("[w%d] FAIL upload %s (%s): %v", workerID, it.SKU, it.Name, err)
					continue
				}

				if err := db.Exec(`
					UPDATE master_products
					SET images = ARRAY[?]::varchar[], updated_at = now()
					WHERE id = ?
				`, fileURL, it.ID).Error; err != nil {
					failCount.Add(1)
					log.Printf("[w%d] FAIL db update %s (%s): %v", workerID, it.SKU, it.Name, err)
					continue
				}

				done := okCount.Add(1)
				log.Printf("[w%d] OK [%d/%d] %s | %s -> %s (%s, %dKB)", workerID, done, len(items), it.Vertical, it.SKU, fileURL, modelUsed, len(webpRes.Data)/1024)
			}
		}(w + 1)
	}

	wg.Wait()
	log.Printf("Finished: ok=%d failed=%d total=%d", okCount.Load(), failCount.Load(), len(items))
	if failCount.Load() > 0 {
		log.Fatalf("Some images failed (%d); re-run command to resume remaining rows.", failCount.Load())
	}
}
