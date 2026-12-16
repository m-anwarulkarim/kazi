package reelsync

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Params describes a product-level video/reel attachment coming from Merchant or Admin product CRUD.
type Params struct {
	ProductID    uuid.UUID
	MerchantID   uuid.UUID
	AuthorID     uuid.UUID
	ProductName  string
	ThumbnailURL string
	VideoURL     string
	ReelID       *uuid.UUID
	IsAdmin      bool
	// ShouldSync controls whether this save explicitly touched video_url or reel_id.
	// When false (e.g. a partial price/stock PATCH), existing product reel links are preserved.
	ShouldSync bool
}

// Result returns the canonical video_url and reel_id written back to products.
type Result struct {
	VideoURL string
	ReelID   *uuid.UUID
}

// SyncProductReel keeps products.video_url / products.reel_id and shoppable_reels in lockstep.
// - If ReelID is set: validates the reel belongs to MerchantID, links products.reel_id + video_url,
//   and ensures ProductID is in shoppable_reels.product_ids.
// - If VideoURL is set without ReelID: updates an existing primary_product_id reel in place or
//   creates a new store reel (store_only for merchants, public_and_store for admins) and links it.
// - If both are empty (and ShouldSync is true): clears products.video_url and products.reel_id.
func SyncProductReel(ctx context.Context, db *gorm.DB, p Params) (Result, error) {
	if db == nil || !p.ShouldSync || p.ProductID == uuid.Nil || p.MerchantID == uuid.Nil {
		return Result{VideoURL: strings.TrimSpace(p.VideoURL), ReelID: p.ReelID}, nil
	}

	cleanURL := strings.TrimSpace(p.VideoURL)

	// Case 1: Explicit existing reel linked
	if p.ReelID != nil && *p.ReelID != uuid.Nil {
		var reel struct {
			ID       uuid.UUID `gorm:"column:id"`
			VideoURL string    `gorm:"column:video_url"`
		}
		err := db.WithContext(ctx).Raw(
			`SELECT id, video_url FROM shoppable_reels WHERE id = ? AND (merchant_id = ? OR ? = true) LIMIT 1`,
			*p.ReelID, p.MerchantID, p.IsAdmin,
		).Scan(&reel).Error
		if err != nil {
			return Result{}, err
		}
		if reel.ID != uuid.Nil {
			finalURL := cleanURL
			if finalURL == "" {
				finalURL = reel.VideoURL
			}
			_ = db.WithContext(ctx).Exec(
				`UPDATE products SET reel_id = ?, video_url = ? WHERE id = ?`,
				reel.ID, finalURL, p.ProductID,
			).Error
			_ = db.WithContext(ctx).Exec(`
				UPDATE shoppable_reels
				SET product_ids = CASE
				        WHEN NOT (? = ANY(COALESCE(product_ids, '{}'::uuid[])))
				        THEN array_append(COALESCE(product_ids, '{}'::uuid[]), ?)
				        ELSE product_ids
				    END,
				    primary_product_id = COALESCE(primary_product_id, ?),
				    updated_at = now()
				WHERE id = ?`,
				p.ProductID, p.ProductID, p.ProductID, reel.ID,
			).Error
			id := reel.ID
			return Result{VideoURL: finalURL, ReelID: &id}, nil
		}
	}

	// Case 2: Both empty -> detach reel from product
	if cleanURL == "" {
		_ = db.WithContext(ctx).Exec(
			`UPDATE products SET reel_id = NULL, video_url = '' WHERE id = ?`,
			p.ProductID,
		).Error
		return Result{VideoURL: "", ReelID: nil}, nil
	}

	// Case 3: VideoURL provided without explicit ReelID -> upsert store reel for this product
	var existingID uuid.UUID
	_ = db.WithContext(ctx).Raw(
		`SELECT id FROM shoppable_reels WHERE primary_product_id = ? AND merchant_id = ? ORDER BY created_at DESC LIMIT 1`,
		p.ProductID, p.MerchantID,
	).Scan(&existingID).Error

	if existingID != uuid.Nil {
		_ = db.WithContext(ctx).Exec(`
			UPDATE shoppable_reels
			SET video_url = ?,
			    thumbnail_url = CASE WHEN ? <> '' THEN ? ELSE thumbnail_url END,
			    updated_at = now()
			WHERE id = ?`,
			cleanURL, strings.TrimSpace(p.ThumbnailURL), strings.TrimSpace(p.ThumbnailURL), existingID,
		).Error
		_ = db.WithContext(ctx).Exec(
			`UPDATE products SET reel_id = ?, video_url = ? WHERE id = ?`,
			existingID, cleanURL, p.ProductID,
		).Error
		id := existingID
		return Result{VideoURL: cleanURL, ReelID: &id}, nil
	}

	// Resolve store country & fallback author_id
	var storeMeta struct {
		CountryID *uuid.UUID `gorm:"column:country_id"`
		UserID    *uuid.UUID `gorm:"column:user_id"`
	}
	_ = db.WithContext(ctx).Raw(
		`SELECT country_id, user_id FROM merchants WHERE id = ? LIMIT 1`, p.MerchantID,
	).Scan(&storeMeta).Error

	authorID := p.AuthorID
	if authorID == uuid.Nil && storeMeta.UserID != nil {
		authorID = *storeMeta.UserID
	}
	if authorID == uuid.Nil {
		// Cannot satisfy author_id NOT NULL; still store video_url on product.
		_ = db.WithContext(ctx).Exec(`UPDATE products SET video_url = ? WHERE id = ?`, cleanURL, p.ProductID).Error
		return Result{VideoURL: cleanURL, ReelID: nil}, nil
	}

	title := strings.TrimSpace(p.ProductName)
	if title == "" {
		title = "Product Reel"
	}
	if len(title) > 190 {
		title = title[:190]
	}

	visibility := "store_only"
	mainApproved := false
	if p.IsAdmin {
		visibility = "public_and_store"
		mainApproved = true
	}

	newReelID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO shoppable_reels (
			id, author_id, merchant_id, country_id, primary_product_id,
			title, video_url, thumbnail_url, product_ids, tags,
			visibility, main_feed_approved, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ARRAY[?::uuid], ARRAY['product','shoppable'], ?, ?, 'published')`,
		newReelID, authorID, p.MerchantID, storeMeta.CountryID, p.ProductID,
		title, cleanURL, strings.TrimSpace(p.ThumbnailURL), p.ProductID,
		visibility, mainApproved,
	).Error; err != nil {
		return Result{}, err
	}

	_ = db.WithContext(ctx).Exec(
		`UPDATE products SET reel_id = ?, video_url = ? WHERE id = ?`,
		newReelID, cleanURL, p.ProductID,
	).Error
	return Result{VideoURL: cleanURL, ReelID: &newReelID}, nil
}
