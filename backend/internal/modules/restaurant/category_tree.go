package restaurant

import (
	"sync"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EnsureCategoryTreeSchema mirrors migration 000120 and seeds the Turbo Mart category tree
// (previously hardcoded in the frontend) the first time it runs. Seeds are ordinary rows the
// admin can rename, re-image, reorder, nest or delete.

var categoryTreeSchemaOnce sync.Once

func EnsureCategoryTreeSchema(db *gorm.DB) {
	if db == nil {
		return
	}
		categoryTreeSchemaOnce.Do(func() {
stmts := []string{
		`ALTER TABLE merchant_categories ADD COLUMN IF NOT EXISTS vertical VARCHAR(30) NOT NULL DEFAULT 'food'`,
		`CREATE INDEX IF NOT EXISTS idx_mc_vertical_parent ON merchant_categories (vertical, parent_id, sort_order)`,
		`ALTER TABLE product_categories ADD COLUMN IF NOT EXISTS created_by_role VARCHAR(20) NOT NULL DEFAULT 'merchant'`,
		`ALTER TABLE product_categories ADD COLUMN IF NOT EXISTS is_locked_by_admin BOOLEAN NOT NULL DEFAULT false`,
		`CREATE TABLE IF NOT EXISTS merchant_category_policies (
			merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
			mode VARCHAR(30) NOT NULL DEFAULT 'inherit',
			note TEXT,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
	}
	for _, s := range stmts {
		_ = db.Exec(s).Error
	}

	var existing int64
	_ = db.Raw(`SELECT COUNT(*) FROM merchant_categories WHERE vertical = 'grocery_mart'`).Scan(&existing).Error
	if existing > 0 {
		return
	}
	type seed struct {
		slug, name, nameBn, img string
		order                   int
		children                [][3]string // slug, name, nameBn
	}
	img := func(id string) string {
		return "https://images.unsplash.com/" + id + "?w=500&auto=format&fit=crop&q=80"
	}
	seeds := []seed{
		{"mart-dairy", "Dairy & Eggs", "", img("photo-1550583724-b2692b85b150"), 1,
			[][3]string{{"mart-milk", "Milk", ""}, {"mart-eggs", "Eggs", ""}, {"mart-butter-cheese", "Butter & Cheese", ""}}},
		{"mart-vegetables", "Fresh Vegetables", "", img("photo-1546470427-e26264be0b0d"), 2,
			[][3]string{{"mart-leafy", "Leafy Greens", ""}, {"mart-roots", "Roots & Tubers", ""}}},
		{"mart-staples", "Rice, Lentils & Oil", "", img("photo-1586201375761-83865001e31c"), 3,
			[][3]string{{"mart-rice", "Rice", ""}, {"mart-lentils", "Lentils", ""}, {"mart-oil", "Cooking Oil", ""}}},
		{"mart-snacks", "Snacks & Chips", "", img("photo-1558961363-fa8fdf82db35"), 4, nil},
		{"mart-drinks", "Juice & Drinks", "", img("photo-1546173159-315724a31696"), 5,
			[][3]string{{"mart-tea-coffee", "Tea & Coffee", ""}, {"mart-juice", "Juice", ""}, {"mart-soft-drinks", "Soft Drinks", ""}}},
		{"mart-pharmacy", "Pharmacy & Safety", "", img("photo-1584308666744-24d5c474f2ae"), 6, nil},
		{"mart-personal-care", "Personal Care", "", img("photo-1607602132700-068258431c6c"), 7, nil},
	}
	for _, s := range seeds {
		vert := "grocery_mart"
		if s.slug == "mart-pharmacy" {
			vert = "pharmacy"
		}
		_ = db.Exec(`INSERT INTO merchant_categories (name, name_bn, slug, icon_url, sort_order, is_active, vertical, taxonomy_type)
			VALUES (?, ?, ?, ?, ?, true, ?, 'category') ON CONFLICT (slug) DO NOTHING`,
			s.name, s.nameBn, s.slug, s.img, s.order, vert).Error
		for i, c := range s.children {
			_ = db.Exec(`INSERT INTO merchant_categories (name, name_bn, slug, parent_id, sort_order, is_active, vertical, taxonomy_type)
				SELECT ?, ?, ?, p.id, ?, true, ?, 'category' FROM merchant_categories p WHERE p.slug = ?
				ON CONFLICT (slug) DO NOTHING`, c[1], c[2], c[0], i+1, vert, s.slug).Error
		}
	}

	})
}


// expandCuisineDescendants returns ids plus every descendant category id, so filtering by a
// parent ("Asian") also matches dishes tagged with its children ("Thai", "Japanese"...).
func expandCuisineDescendants(ctx context.Context, db *gorm.DB, ids []uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return ids
	}
	var out []uuid.UUID
	err := db.WithContext(ctx).Raw(`
		WITH RECURSIVE tree AS (
			SELECT id FROM merchant_categories WHERE id IN ?
			UNION
			SELECT c.id FROM merchant_categories c JOIN tree t ON c.parent_id = t.id
		)
		SELECT id FROM tree`, ids).Scan(&out).Error
	if err != nil || len(out) == 0 {
		return ids
	}
	return out
}
