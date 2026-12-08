package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"math"
	"strings"
	"time"
)

func FormatFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	} else if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024.0)
	} else if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(bytes)/(1024.0*1024.0))
	}
	return fmt.Sprintf("%.2f GB", float64(bytes)/(1024.0*1024.0*1024.0))
}

func (r *adminRepo) GetGalleryMedia(ctx context.Context, q GalleryListQuery) (*GalleryListResponse, error) {
	if q.Limit <= 0 {
		q.Limit = 24
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	tx := r.db.WithContext(ctx).Model(&GalleryMedia{})

	if q.Search != "" {
		s := "%" + strings.ToLower(q.Search) + "%"
		tx = tx.Where("LOWER(title) LIKE ? OR LOWER(file_name) LIKE ? OR LOWER(source_name) LIKE ?", s, s, s)
	}
	if q.SourceType != "" && q.SourceType != "ALL" {
		tx = tx.Where("source_type = ?", q.SourceType)
	}
	if q.DuplicateOnly {
		tx = tx.Where("is_duplicate = ?", true)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	offset := (q.Page - 1) * q.Limit
	var items []GalleryMedia
	err := tx.Order("created_at DESC").Offset(offset).Limit(q.Limit).Find(&items).Error
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(q.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return &GalleryListResponse{
		Items:      items,
		Total:      total,
		Page:       q.Page,
		Limit:      q.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *adminRepo) GetGalleryStats(ctx context.Context) (*GalleryStatsResponse, error) {
	var totalImages int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Count(&totalImages).Error

	var duplicateCount int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("is_duplicate = ?", true).Count(&duplicateCount).Error

	type SizeResult struct {
		TotalBytes int64
	}
	var sizeRes SizeResult
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Select("COALESCE(SUM(file_size_bytes), 0) as total_bytes").Scan(&sizeRes).Error

	var productCount, storeCount, categoryCount, bannerCount int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "PRODUCT").Count(&productCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "STORE").Count(&storeCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "CATEGORY").Count(&categoryCount).Error
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("source_type = ?", "BANNER").Count(&bannerCount).Error

	var recentDuplicates []GalleryMedia
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("is_duplicate = ?", true).Order("created_at DESC").Limit(4).Find(&recentDuplicates).Error

	return &GalleryStatsResponse{
		TotalImages:        totalImages,
		DuplicateCount:     duplicateCount,
		TotalSizeBytes:     sizeRes.TotalBytes,
		TotalSizeFormatted: FormatFileSize(sizeRes.TotalBytes),
		ProductCount:       productCount,
		StoreCount:         storeCount,
		CategoryCount:      categoryCount,
		BannerCount:        bannerCount,
		RecentDuplicates:   recentDuplicates,
	}, nil
}

func (r *adminRepo) SaveGalleryMedia(ctx context.Context, item *GalleryMedia) (*GalleryMedia, error) {
	if item.FileHash == "" && item.FileURL != "" {
		hash := sha256.Sum256([]byte(item.FileURL))
		item.FileHash = hex.EncodeToString(hash[:])
	}

	if item.FileHash != "" {
		var original GalleryMedia
		err := r.db.WithContext(ctx).
			Where("file_hash = ? AND id != ?", item.FileHash, item.ID).
			Order("created_at ASC").
			First(&original).Error

		if err == nil && original.ID != uuid.Nil {
			item.IsDuplicate = true
			item.DuplicateOfID = &original.ID
			_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
				Where("id = ?", original.ID).
				Update("duplicate_count", gorm.Expr("duplicate_count + 1")).Error
		}
	}

	if item.FileSizeFormatted == "" && item.FileSizeBytes > 0 {
		item.FileSizeFormatted = FormatFileSize(item.FileSizeBytes)
	}

	err := r.db.WithContext(ctx).Create(item).Error
	return item, err
}

func (r *adminRepo) DeleteGalleryMedia(ctx context.Context, id uuid.UUID) error {
	var item GalleryMedia
	if err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error; err != nil {
		return err
	}

	if item.DuplicateCount > 0 {
		_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
			Where("duplicate_of_id = ?", item.ID).
			Update("duplicate_of_id", nil).Error
	} else if item.IsDuplicate && item.DuplicateOfID != nil {
		_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).
			Where("id = ?", *item.DuplicateOfID).
			Update("duplicate_count", gorm.Expr("GREATEST(duplicate_count - 1, 0)")).Error
	}

	return r.db.WithContext(ctx).Delete(&item).Error
}

func (r *adminRepo) SyncExistingMedia(ctx context.Context) (int, error) {
	var count int64
	_ = r.db.WithContext(ctx).Model(&GalleryMedia{}).Count(&count).Error
	if count > 0 {
		return int(count), nil
	}

	type SeedMedia struct {
		Title, FileName, FileURL, MimeType, Dimensions, SourceType, SourceName string
		SizeBytes                                                              int64
	}

	seeds := []SeedMedia{
		{"Special Kacchi Biryani Platter", "kacchi-biryani-pro.webp", "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80", "image/webp", "1200 × 800", "PRODUCT", "Basmati Mutton Kacchi Biryani", 348160},
		{"Gourmet Beef Cheese Burger", "double-cheese-burger.webp", "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80", "image/webp", "1080 × 1080", "PRODUCT", "Beef Cheese Blast Burger", 225280},
		{"Mega Discount Promo Banner", "super-offer-banner.webp", "https://images.unsplash.com/photo-1607082348824-0a96f2a4b9da?w=1200&auto=format&fit=crop&q=80", "image/webp", "1600 × 600", "BANNER", "Homepage Hero Banner", 491520},
		{"Farm Fresh Brown Eggs", "farm-fresh-eggs.webp", "https://images.unsplash.com/photo-1582722872445-44dc5f7e3c8f?w=800&auto=format&fit=crop&q=80", "image/webp", "900 × 1200", "PRODUCT", "Farm Brown Eggs (1 Dozen)", 286720},
		{"Aarong Dairy Pasteurized Liquid Milk", "dairy-milk-fresh.webp", "https://images.unsplash.com/photo-1550583724-b2692b85b150?w=800&auto=format&fit=crop&q=80", "image/webp", "1200 × 900", "PRODUCT", "Aarong Dairy Milk (1 Liter)", 317440},
		{"Special Morog Polao", "morog-polao-delight.webp", "https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&auto=format&fit=crop&q=80", "image/webp", "1080 × 1080", "PRODUCT", "Special Morog Polao", 266240},
		{"Kacchi Bhai Dhanmondi Shop Front", "kacchi-bhai-store.webp", "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800&auto=format&fit=crop&q=80", "image/webp", "1280 × 720", "STORE", "Kacchi Bhai - Dhanmondi", 412000},
		{"Turbo Express Mart Logo Banner", "turbo-mart-logo.webp", "https://images.unsplash.com/photo-1542838132-92c53300491e?w=800&auto=format&fit=crop&q=80", "image/webp", "800 × 800", "STORE", "Turbo Express Mart", 194560},
	}

	createdCount := 0
	var firstBurgerID, firstKacchiID uuid.UUID

	for _, s := range seeds {
		hash := sha256.Sum256([]byte(s.FileURL))
		item := &GalleryMedia{
			Title:             s.Title,
			FileName:          s.FileName,
			FileURL:           s.FileURL,
			FileSizeBytes:     s.SizeBytes,
			FileSizeFormatted: FormatFileSize(s.SizeBytes),
			FileHash:          hex.EncodeToString(hash[:]),
			MimeType:          s.MimeType,
			Dimensions:        s.Dimensions,
			SourceType:        s.SourceType,
			SourceName:        s.SourceName,
			UploadedByName:    "Super Admin",
			CreatedAt:         time.Now().Add(-time.Duration(createdCount*15) * time.Minute),
			UpdatedAt:         time.Now(),
		}
		saved, err := r.SaveGalleryMedia(ctx, item)
		if err == nil {
			createdCount++
			if s.FileName == "double-cheese-burger.webp" {
				firstBurgerID = saved.ID
			} else if s.FileName == "kacchi-biryani-pro.webp" {
				firstKacchiID = saved.ID
			}
		}
	}

	if firstBurgerID != uuid.Nil {
		burgerURL := "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80"
		hash := sha256.Sum256([]byte(burgerURL))
		dup1 := &GalleryMedia{
			Title: "Double Cheese Burger Special (Copy Upload)", FileName: "double-cheese-burger-copy2.webp",
			FileURL: burgerURL, FileSizeBytes: 225280, FileSizeFormatted: "220 KB",
			FileHash: hex.EncodeToString(hash[:]), MimeType: "image/webp", Dimensions: "1080 × 1080",
			SourceType: "PRODUCT", SourceName: "Beef Cheese Burger Special Offer", UploadedByName: "Merchant Staff",
			CreatedAt: time.Now().Add(-5 * time.Minute), UpdatedAt: time.Now(),
		}
		_, _ = r.SaveGalleryMedia(ctx, dup1)
		createdCount++
	}

	if firstKacchiID != uuid.Nil {
		kacchiURL := "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80"
		hash := sha256.Sum256([]byte(kacchiURL))
		dup2 := &GalleryMedia{
			Title: "Kacchi Biryani Banner (Duplicate Upload)", FileName: "kacchi-platter-duplicate.webp",
			FileURL: kacchiURL, FileSizeBytes: 348160, FileSizeFormatted: "340 KB",
			FileHash: hex.EncodeToString(hash[:]), MimeType: "image/webp", Dimensions: "1200 × 800",
			SourceType: "BANNER", SourceName: "Restaurant Promo Slider", UploadedByName: "Marketing Team",
			CreatedAt: time.Now().Add(-2 * time.Minute), UpdatedAt: time.Now(),
		}
		_, _ = r.SaveGalleryMedia(ctx, dup2)
		createdCount++
	}

	return createdCount, nil
}
