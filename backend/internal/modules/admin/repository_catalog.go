package admin

import (
	"context"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

func (r *adminRepo) GetProducts(ctx context.Context, merchantID uuid.UUID) ([]models.Product, error) {
	var items []models.Product
	tx := r.db.WithContext(ctx).Preload("Merchant").Preload("Category").Preload("Addons").Where("archived_at IS NULL")
	if merchantID != uuid.Nil {
		tx = tx.Where("merchant_id = ?", merchantID)
	}
	err := tx.Order("sort_order DESC, created_at DESC").Find(&items).Error
	return items, err
}

func (r *adminRepo) GetProductByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	var item models.Product
	err := r.db.WithContext(ctx).Preload("Merchant").Preload("Category").Preload("Addons").Preload("Variants.Options").First(&item, "id = ?", id).Error
	if err != nil {
		return nil, err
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

func (r *adminRepo) CreateCategory(ctx context.Context, cat *models.ProductCategory) error {
	return r.db.WithContext(ctx).Create(cat).Error
}

func (r *adminRepo) UpdateCategory(ctx context.Context, cat *models.ProductCategory) error {
	return r.db.WithContext(ctx).Save(cat).Error
}

func (r *adminRepo) ReassignCategoryProductsMerchant(ctx context.Context, categoryID, newMerchantID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Exec("UPDATE products SET merchant_id = ?, updated_at = now() WHERE category_id = ?", newMerchantID, categoryID).Error
}

func (r *adminRepo) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
