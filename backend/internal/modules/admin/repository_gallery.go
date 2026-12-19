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
	if q.UploadedByID != nil {
		tx = tx.Where("uploaded_by_id = ?", *q.UploadedByID)
	}
	if q.MerchantUserID != nil {
		tx = tx.Where(`(uploaded_by_id = ? OR
			(source_type = 'PRODUCT' AND source_id IN (SELECT p.id FROM products p JOIN merchants m ON m.id = p.merchant_id WHERE m.user_id = ?)) OR
			(source_type = 'CATEGORY' AND source_id IN (SELECT c.id FROM product_categories c JOIN merchants m ON m.id = c.merchant_id WHERE m.user_id = ?)) OR
			(source_type = 'STORE' AND source_id IN (SELECT m.id FROM merchants m WHERE m.user_id = ?)))`,
			*q.MerchantUserID, *q.MerchantUserID, *q.MerchantUserID, *q.MerchantUserID)
	}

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
	type seedMedia struct {
		ID         uuid.UUID `gorm:"column:id"`
		Title      string    `gorm:"column:title"`
		FileURL    string    `gorm:"column:file_url"`
		SourceType string    `gorm:"column:source_type"`
	}
	var records []seedMedia
	query := `
		SELECT p.id, p.name AS title, image.file_url, 'PRODUCT' AS source_type
		FROM products p CROSS JOIN LATERAL unnest(p.image_urls) AS image(file_url)
		UNION ALL SELECT p.id, p.name, image.file_url, 'PRODUCT' FROM master_products p CROSS JOIN LATERAL unnest(p.images) AS image(file_url)
		UNION ALL SELECT c.id, c.name, c.icon_url, 'CATEGORY' FROM product_categories c WHERE c.icon_url IS NOT NULL
		UNION ALL SELECT c.id, c.name, c.icon_url, 'CATEGORY' FROM merchant_categories c WHERE c.icon_url IS NOT NULL
		UNION ALL SELECT c.id, c.name, c.cover_url, 'CATEGORY' FROM merchant_categories c WHERE c.cover_url IS NOT NULL
		UNION ALL SELECT m.id, m.business_name, m.cover_image_url, 'STORE' FROM merchants m WHERE m.cover_image_url IS NOT NULL
		UNION ALL SELECT m.id, m.business_name, m.logo_url, 'STORE' FROM merchants m WHERE m.logo_url IS NOT NULL
		UNION ALL SELECT b.id, b.title, b.image_url, 'BANNER' FROM banners b WHERE b.image_url IS NOT NULL
	`
	if err := r.db.WithContext(ctx).Raw(query).Scan(&records).Error; err != nil {
		return 0, err
	}
	created := 0
	seen := make(map[string]bool)
	for _, record := range records {
		url := strings.TrimSpace(record.FileURL)
		if url == "" || seen[url] {
			continue
		}
		seen[url] = true
		var existing int64
		if err := r.db.WithContext(ctx).Model(&GalleryMedia{}).Where("file_url = ?", url).Count(&existing).Error; err != nil {
			return created, err
		}
		if existing > 0 {
			continue
		}
		hash := sha256.Sum256([]byte(url))
		name := url
		if pos := strings.LastIndex(name, "/"); pos >= 0 {
			name = name[pos+1:]
		}
		if pos := strings.Index(name, "?"); pos >= 0 {
			name = name[:pos]
		}
		if len(name) > 255 {
			name = name[:255]
		}
		title := record.Title
		if len(title) > 200 {
			title = title[:200]
		}
		item := &GalleryMedia{Title: title, FileName: name, FileURL: url,
			FileHash: hex.EncodeToString(hash[:]), SourceType: record.SourceType,
			SourceName: record.Title, SourceID: &record.ID, MimeType: "image/webp",
			UploadedByName: "Catalog sync"}
		if _, err := r.SaveGalleryMedia(ctx, item); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}
