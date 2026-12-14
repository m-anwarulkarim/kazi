package admin

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

func (r *adminRepo) GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error) {
	var items []models.Product
	tx := r.db.WithContext(ctx).Preload("Merchant.Country").Preload("Category").Preload("Addons").Where("archived_at IS NULL")
	if merchantID != uuid.Nil {
		tx = tx.Where("merchant_id = ?", merchantID)
	}
	err := tx.Order("sort_order DESC, created_at DESC").Find(&items).Error
	if err != nil || len(items) == 0 {
		return items, err
	}

	masterSet := make(map[uuid.UUID]struct{})
	masterIDs := make([]uuid.UUID, 0)
	for _, it := range items {
		if it.MasterProductID != nil && *it.MasterProductID != uuid.Nil {
			if _, ok := masterSet[*it.MasterProductID]; !ok {
				masterSet[*it.MasterProductID] = struct{}{}
				masterIDs = append(masterIDs, *it.MasterProductID)
			}
		}
	}
	if len(masterIDs) > 0 {
		type assignRow struct {
			MasterProductID uuid.UUID `gorm:"column:master_product_id"`
			MerchantID      uuid.UUID `gorm:"column:merchant_id"`
			BusinessName    string    `gorm:"column:business_name"`
		}
		var rows []assignRow
		if qErr := r.db.WithContext(ctx).
			Table("products p").
			Select("p.master_product_id, p.merchant_id, COALESCE(m.business_name, '') AS business_name").
			Joins("JOIN merchants m ON m.id = p.merchant_id").
			Where("p.master_product_id IN ? AND p.deleted_at IS NULL AND p.archived_at IS NULL", masterIDs).
			Order("m.business_name ASC").
			Scan(&rows).Error; qErr == nil {
			byMasterIDs := make(map[uuid.UUID][]uuid.UUID, len(masterIDs))
			byMasterNames := make(map[uuid.UUID][]string, len(masterIDs))
			seenPerMaster := make(map[string]struct{}, len(rows))
			for _, rw := range rows {
				k := rw.MasterProductID.String() + "|" + rw.MerchantID.String()
				if _, dup := seenPerMaster[k]; dup {
					continue
				}
				seenPerMaster[k] = struct{}{}
				byMasterIDs[rw.MasterProductID] = append(byMasterIDs[rw.MasterProductID], rw.MerchantID)
				if strings.TrimSpace(rw.BusinessName) != "" {
					byMasterNames[rw.MasterProductID] = append(byMasterNames[rw.MasterProductID], rw.BusinessName)
				}
			}
			for i := range items {
				if items[i].MasterProductID != nil {
					if mids := byMasterIDs[*items[i].MasterProductID]; len(mids) > 0 {
						items[i].AssignedMerchantIDs = mids
						items[i].AssignedStoreNames = byMasterNames[*items[i].MasterProductID]
						items[i].AssignedStoreCount = len(mids)
					}
				}
			}
		}
	}

	// Hydrate all linked categories per product from product_category_links
	productIDs := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		productIDs = append(productIDs, it.ID)
	}
	if len(productIDs) > 0 {
		type catLinkRow struct {
			ProductID  uuid.UUID `gorm:"column:product_id"`
			CategoryID uuid.UUID `gorm:"column:category_id"`
			Name       string    `gorm:"column:name"`
		}
		var linkRows []catLinkRow
		if qErr := r.db.WithContext(ctx).
			Table("product_category_links pcl").
			Select("pcl.product_id, pcl.category_id, COALESCE(pc.name, '') AS name").
			Joins("JOIN product_categories pc ON pc.id = pcl.category_id").
			Where("pcl.product_id IN ?", productIDs).
			Order("pcl.is_primary DESC, pc.name ASC").
			Scan(&linkRows).Error; qErr == nil {
			byProdCatIDs := make(map[uuid.UUID][]uuid.UUID, len(productIDs))
			byProdCatNames := make(map[uuid.UUID][]string, len(productIDs))
			seenCat := make(map[string]struct{}, len(linkRows))
			for _, rw := range linkRows {
				k := rw.ProductID.String() + "|" + rw.CategoryID.String()
				if _, dup := seenCat[k]; dup {
					continue
				}
				seenCat[k] = struct{}{}
				byProdCatIDs[rw.ProductID] = append(byProdCatIDs[rw.ProductID], rw.CategoryID)
				if strings.TrimSpace(rw.Name) != "" {
					byProdCatNames[rw.ProductID] = append(byProdCatNames[rw.ProductID], rw.Name)
				}
			}
			for i := range items {
				if cids := byProdCatIDs[items[i].ID]; len(cids) > 0 {
					items[i].CategoryIDs = cids
					items[i].CategoryNames = byProdCatNames[items[i].ID]
				} else if items[i].CategoryID != nil && *items[i].CategoryID != uuid.Nil {
					items[i].CategoryIDs = []uuid.UUID{*items[i].CategoryID}
					if items[i].Category != nil && strings.TrimSpace(items[i].Category.Name) != "" {
						items[i].CategoryNames = []string{items[i].Category.Name}
					}
				}
			}
		}
	}
	return items, nil
}

func (r *adminRepo) GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	var item models.Product
	err := r.db.WithContext(ctx).
		Preload("Merchant").
		Preload("Category").
		Preload("Addons").
		Preload("Variants.Options").
		Preload("SKUVariants", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		Preload("ModifierGroups", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_active = true").Order("sort_order ASC")
		}).
		Preload("ModifierGroups.Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).
		First(&item, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	var linkIDs []uuid.UUID
	_ = r.db.WithContext(ctx).
		Table("product_category_links").
		Where("product_id = ?", item.ID).
		Order("is_primary DESC").
		Pluck("category_id", &linkIDs).Error
	if len(linkIDs) > 0 {
		item.CategoryIDs = linkIDs
	} else if item.CategoryID != nil && *item.CategoryID != uuid.Nil {
		item.CategoryIDs = []uuid.UUID{*item.CategoryID}
	}
	return &item, nil
}

func (r *adminRepo) CreateProduct(ctx context.Context, item *models.Product) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *adminRepo) UpdateProduct(ctx context.Context, item *models.Product) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *adminRepo) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Product{}, "id = ?", id).Error
}

func (r *adminRepo) GetCategories(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	var cats []models.ProductCategory
	tx := r.db.WithContext(ctx).
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "merchant_id", "category_id", "name").Where("deleted_at IS NULL AND archived_at IS NULL")
		}).
		Preload("Merchant")
	if merchantID != uuid.Nil {
		tx = tx.Where("merchant_id = ?", merchantID)
	}
	err := tx.Order("sort_order ASC, name ASC").Find(&cats).Error
	return cats, err
}

func (r *adminRepo) GetCategoryByID(ctx context.Context, id uuid.UUID) (*models.ProductCategory, error) {
	var cat models.ProductCategory
	err := r.db.WithContext(ctx).
		Preload("Products", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "merchant_id", "category_id", "name").Where("deleted_at IS NULL AND archived_at IS NULL")
		}).
		Preload("Merchant").
		Where("id = ?", id).
		First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *adminRepo) ensureUniqueStoreCategorySlug(ctx context.Context, merchantID uuid.UUID, base string, excludeID *uuid.UUID) string {
	slug := slugifyAdmin(base)
	candidate := slug
	for attempt := 0; attempt < 10; attempt++ {
		var cnt int64
		q := r.db.WithContext(ctx).Model(&models.ProductCategory{}).
			Where("merchant_id = ? AND slug = ?", merchantID, candidate)
		if excludeID != nil && *excludeID != uuid.Nil {
			q = q.Where("id != ?", *excludeID)
		}
		_ = q.Count(&cnt).Error
		if cnt == 0 {
			return candidate
		}
		if attempt < 5 {
			candidate = fmt.Sprintf("%s-%d", slug, attempt+2)
		} else {
			candidate = fmt.Sprintf("%s-%s", slug, uuid.New().String()[:6])
		}
	}
	return fmt.Sprintf("%s-%s", slug, uuid.New().String()[:8])
}

func (r *adminRepo) validateStoreCategoryParent(ctx context.Context, merchantID, selfID uuid.UUID, parentID *uuid.UUID) error {
	if parentID == nil || *parentID == uuid.Nil {
		return nil
	}
	if selfID != uuid.Nil && *parentID == selfID {
		return fmt.Errorf("category cannot be its own parent")
	}
	var parent models.ProductCategory
	if err := r.db.WithContext(ctx).Select("id", "merchant_id", "parent_id").Where("id = ?", *parentID).First(&parent).Error; err != nil {
		return fmt.Errorf("parent category not found")
	}
	if parent.MerchantID != merchantID {
		return fmt.Errorf("parent category belongs to a different store")
	}
	if selfID != uuid.Nil {
		visited := map[uuid.UUID]bool{selfID: true}
		cur := *parentID
		for i := 0; i < 25; i++ {
			if visited[cur] {
				return fmt.Errorf("circular category hierarchy detected")
			}
			visited[cur] = true
			var node models.ProductCategory
			if err := r.db.WithContext(ctx).Select("parent_id").Where("id = ?", cur).First(&node).Error; err != nil || node.ParentID == nil {
				break
			}
			cur = *node.ParentID
		}
	}
	return nil
}

func (r *adminRepo) CreateCategory(ctx context.Context, cat *models.ProductCategory) error {
	if err := r.validateStoreCategoryParent(ctx, cat.MerchantID, uuid.Nil, cat.ParentID); err != nil {
		return err
	}
	slugBase := cat.Name
	if cat.Slug != nil && strings.TrimSpace(*cat.Slug) != "" {
		slugBase = strings.TrimSpace(*cat.Slug)
	}
	uniqueSlug := r.ensureUniqueStoreCategorySlug(ctx, cat.MerchantID, slugBase, nil)
	cat.Slug = &uniqueSlug
	if cat.CreatedByRole == "" {
		cat.CreatedByRole = "admin"
	}
	return r.db.WithContext(ctx).Create(cat).Error
}

func (r *adminRepo) UpdateCategory(ctx context.Context, cat *models.ProductCategory) error {
	if err := r.validateStoreCategoryParent(ctx, cat.MerchantID, cat.ID, cat.ParentID); err != nil {
		return err
	}
	slugBase := cat.Name
	if cat.Slug != nil && strings.TrimSpace(*cat.Slug) != "" {
		slugBase = strings.TrimSpace(*cat.Slug)
	}
	uniqueSlug := r.ensureUniqueStoreCategorySlug(ctx, cat.MerchantID, slugBase, &cat.ID)
	cat.Slug = &uniqueSlug
	return r.db.WithContext(ctx).Save(cat).Error
}

func (r *adminRepo) ReassignCategoryProductsMerchant(ctx context.Context, categoryID, newMerchantID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Move entire category subtree + products attached to any category in that subtree
		if err := tx.Exec(`
			WITH RECURSIVE sub AS (
				SELECT id FROM product_categories WHERE id = ?
				UNION ALL
				SELECT pc.id FROM product_categories pc JOIN sub s ON pc.parent_id = s.id
			)
			UPDATE product_categories SET merchant_id = ? WHERE id IN (SELECT id FROM sub)
		`, categoryID, newMerchantID).Error; err != nil {
			return err
		}
		return tx.Exec(`
			WITH RECURSIVE sub AS (
				SELECT id FROM product_categories WHERE id = ?
				UNION ALL
				SELECT pc.id FROM product_categories pc JOIN sub s ON pc.parent_id = s.id
			)
			UPDATE products SET merchant_id = ?, updated_at = now() WHERE category_id IN (SELECT id FROM sub)
		`, categoryID, newMerchantID).Error
	})
}

func (r *adminRepo) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cat models.ProductCategory
		if err := tx.Where("id = ?", id).First(&cat).Error; err != nil {
			return err
		}
		// Promote direct children up one level so deleting a parent never breaks FK constraints
		if err := tx.Exec("UPDATE product_categories SET parent_id = ? WHERE parent_id = ?", cat.ParentID, id).Error; err != nil {
			return err
		}
		_ = tx.Exec("DELETE FROM product_category_links WHERE category_id = ?", id).Error
		if err := tx.Exec("UPDATE products SET category_id = NULL, updated_at = now() WHERE category_id = ?", id).Error; err != nil {
			return err
		}
		res := tx.Where("id = ?", id).Delete(&models.ProductCategory{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
