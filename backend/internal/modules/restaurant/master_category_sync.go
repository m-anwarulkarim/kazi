package restaurant

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SyncMasterCategoriesForMerchant idempotently syncs all active Admin Master Categories
// (merchant_categories) matching a store's Country, Vertical(s), and Service(s) into the
// store's product_categories table.
//
// Safety invariants:
//   - Excludes pure food cuisines (legacy rows without vertical_id/service_id, or rows that
//     exist in cuisine_category_suggestions / product_cuisines).
//   - Uses ON CONFLICT (merchant_id, master_category_id) WHERE master_category_id IS NOT NULL
//     so repeated calls never duplicate categories and always propagate Admin renames, locks,
//     and allow_merchant_subcategories toggles.
//   - Never modifies or deletes merchant-created custom categories (master_category_id IS NULL).
func SyncMasterCategoriesForMerchant(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) error {
	if db == nil || merchantID == uuid.Nil {
		return nil
	}

	var store struct {
		CountryID    *uuid.UUID `gorm:"column:country_id"`
		VerticalID   *uuid.UUID `gorm:"column:vertical_id"`
		ServiceID    *uuid.UUID `gorm:"column:service_id"`
		BusinessType *string    `gorm:"column:business_type"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT country_id, vertical_id, service_id, business_type
		FROM merchants
		WHERE id = ? AND deleted_at IS NULL
		LIMIT 1
	`, merchantID).Scan(&store).Error; err != nil {
		return err
	}

	serviceIDSet := make(map[uuid.UUID]struct{})
	verticalIDSet := make(map[uuid.UUID]struct{})
	verticalSlugSet := make(map[string]struct{})

	if store.ServiceID != nil && *store.ServiceID != uuid.Nil {
		serviceIDSet[*store.ServiceID] = struct{}{}
	}
	if store.VerticalID != nil && *store.VerticalID != uuid.Nil {
		verticalIDSet[*store.VerticalID] = struct{}{}
	}
	if store.BusinessType != nil {
		if v := mapSlugToMasterVertical(*store.BusinessType); v != "" {
			verticalSlugSet[v] = struct{}{}
		}
	}

	var linked []struct {
		ServiceID  uuid.UUID `gorm:"column:service_id"`
		VerticalID uuid.UUID `gorm:"column:vertical_id"`
		Slug       string    `gorm:"column:slug"`
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT ms.service_id, s.vertical_id, COALESCE(s.slug, '') AS slug
		FROM merchant_services ms
		JOIN services s ON s.id = ms.service_id
		WHERE ms.merchant_id = ?
	`, merchantID).Scan(&linked).Error
	for _, row := range linked {
		if row.ServiceID != uuid.Nil {
			serviceIDSet[row.ServiceID] = struct{}{}
		}
		if row.VerticalID != uuid.Nil {
			verticalIDSet[row.VerticalID] = struct{}{}
		}
		if v := mapSlugToMasterVertical(row.Slug); v != "" {
			verticalSlugSet[v] = struct{}{}
		}
	}

	// Fallback: resolve service & vertical from legacy business_type slug if merchant_services is empty.
	if len(serviceIDSet) == 0 && len(verticalIDSet) == 0 && store.BusinessType != nil && strings.TrimSpace(*store.BusinessType) != "" {
		slug := strings.ToLower(strings.TrimSpace(*store.BusinessType))
		if slug == "grocery_mart" || slug == "retail" || slug == "super_store" || slug == "corner_shop" {
			slug = "grocery"
		}
		var fallback struct {
			ServiceID  uuid.UUID `gorm:"column:id"`
			VerticalID uuid.UUID `gorm:"column:vertical_id"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT id, vertical_id FROM services WHERE slug = ? LIMIT 1
		`, slug).Scan(&fallback).Error; err == nil && fallback.ServiceID != uuid.Nil {
			serviceIDSet[fallback.ServiceID] = struct{}{}
			if fallback.VerticalID != uuid.Nil {
				verticalIDSet[fallback.VerticalID] = struct{}{}
			}
		}
	}

	if _, ok := verticalSlugSet["grocery_mart"]; ok {
		verticalSlugSet["grocery"] = struct{}{}
		verticalSlugSet["mart"] = struct{}{}
	}

	if len(serviceIDSet) == 0 && len(verticalIDSet) == 0 && len(verticalSlugSet) == 0 {
		return nil
	}

	serviceIDs := make([]uuid.UUID, 0, len(serviceIDSet))
	for id := range serviceIDSet {
		serviceIDs = append(serviceIDs, id)
	}
	verticalIDs := make([]uuid.UUID, 0, len(verticalIDSet))
	for id := range verticalIDSet {
		verticalIDs = append(verticalIDs, id)
	}
	verticalSlugs := make([]string, 0, len(verticalSlugSet))
	for v := range verticalSlugSet {
		verticalSlugs = append(verticalSlugs, v)
	}

	type masterRow struct {
		ID                         uuid.UUID  `gorm:"column:id"`
		ParentID                   *uuid.UUID `gorm:"column:parent_id"`
		Name                       string     `gorm:"column:name"`
		NameBn                     *string    `gorm:"column:name_bn"`
		Slug                       string     `gorm:"column:slug"`
		IconURL                    *string    `gorm:"column:icon_url"`
		SortOrder                  int        `gorm:"column:sort_order"`
		IsActive                   bool       `gorm:"column:is_active"`
		AllowMerchantSubcategories bool       `gorm:"column:allow_merchant_subcategories"`
		IsLockedByAdmin            bool       `gorm:"column:is_locked_by_admin"`
		Translations               []byte     `gorm:"column:translations"`
	}

	q := db.WithContext(ctx).Table("merchant_categories AS mc").
		Select(`
			mc.id, mc.parent_id, mc.name, mc.name_bn, mc.slug, mc.icon_url,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_active, true) AS is_active,
			COALESCE(mc.allow_merchant_subcategories, true) AS allow_merchant_subcategories,
			COALESCE(mc.is_locked_by_admin, true) AS is_locked_by_admin,
			COALESCE(mc.translations, '{}'::jsonb) AS translations
		`).
		Where("mc.is_active = true").
		Where("COALESCE(mc.taxonomy_type, 'category') = 'category'")

	if store.CountryID != nil && *store.CountryID != uuid.Nil {
		q = q.Where("(mc.country_id IS NULL OR mc.country_id = ?)", *store.CountryID)
	} else {
		q = q.Where("mc.country_id IS NULL")
	}

	var clauses []string
	var clauseArgs []any
	if len(serviceIDs) > 0 {
		clauses = append(clauses, "mc.service_id IN ?")
		clauseArgs = append(clauseArgs, serviceIDs)
	}
	if len(verticalIDs) > 0 {
		clauses = append(clauses, "(mc.service_id IS NULL AND mc.vertical_id IN ?)")
		clauseArgs = append(clauseArgs, verticalIDs)
	}
	if len(verticalSlugs) > 0 {
		clauses = append(clauses, "(mc.service_id IS NULL AND mc.vertical_id IS NULL AND LOWER(COALESCE(mc.vertical, '')) IN ?)")
		clauseArgs = append(clauseArgs, verticalSlugs)
	}
	if len(clauses) > 0 {
		q = q.Where("("+strings.Join(clauses, " OR ")+")", clauseArgs...)
	}

	var masters []masterRow
	if err := q.Order("(mc.parent_id IS NOT NULL) ASC, mc.sort_order ASC, mc.name ASC").Scan(&masters).Error; err != nil {
		return err
	}
	if len(masters) == 0 {
		return nil
	}

	// Topologically order masters (roots first, then children) so parent_id always resolves cleanly.
	byID := make(map[uuid.UUID]masterRow, len(masters))
	for _, m := range masters {
		byID[m.ID] = m
	}
	ordered := make([]masterRow, 0, len(masters))
	placed := make(map[uuid.UUID]bool, len(masters))
	for pass := 0; pass < 6 && len(ordered) < len(masters); pass++ {
		progressed := false
		for _, m := range masters {
			if placed[m.ID] {
				continue
			}
			if m.ParentID == nil || *m.ParentID == uuid.Nil || placed[*m.ParentID] {
				ordered = append(ordered, m)
				placed[m.ID] = true
				progressed = true
			} else if _, parentInSet := byID[*m.ParentID]; !parentInSet {
				ordered = append(ordered, m)
				placed[m.ID] = true
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	for _, m := range masters {
		if !placed[m.ID] {
			ordered = append(ordered, m)
		}
	}

	masterToLocalID := make(map[uuid.UUID]uuid.UUID, len(ordered))
	for _, m := range ordered {
		var localParentID *uuid.UUID
		if m.ParentID != nil && *m.ParentID != uuid.Nil {
			if mapped, ok := masterToLocalID[*m.ParentID]; ok {
				p := mapped
				localParentID = &p
			}
		}

		newID := uuid.New()
		slug := strings.TrimSpace(m.Slug)
		if slug == "" {
			slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(m.Name), " ", "-"))
		}

		transJSON := string(m.Translations)
		if strings.TrimSpace(transJSON) == "" {
			transJSON = "{}"
		}

		var returnedID uuid.UUID
		err := db.WithContext(ctx).Raw(`
			INSERT INTO product_categories (
				id, merchant_id, parent_id, master_category_id, name, name_bn, slug, icon_url,
				sort_order, is_active, created_by_role, is_locked_by_admin, allow_merchant_subcategories, translations
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'admin', ?, ?, ?::jsonb)
			ON CONFLICT (merchant_id, master_category_id) WHERE master_category_id IS NOT NULL
			DO UPDATE SET
				name = EXCLUDED.name,
				name_bn = EXCLUDED.name_bn,
				icon_url = EXCLUDED.icon_url,
				parent_id = EXCLUDED.parent_id,
				sort_order = EXCLUDED.sort_order,
				is_active = EXCLUDED.is_active,
				allow_merchant_subcategories = EXCLUDED.allow_merchant_subcategories,
				is_locked_by_admin = EXCLUDED.is_locked_by_admin,
				translations = EXCLUDED.translations,
				created_by_role = 'admin'
			RETURNING id
		`, newID, merchantID, localParentID, m.ID, m.Name, m.NameBn, slug, m.IconURL,
			m.SortOrder, m.IsActive, m.IsLockedByAdmin, m.AllowMerchantSubcategories, transJSON).Scan(&returnedID).Error
		if err != nil {
			return err
		}
		if returnedID != uuid.Nil {
			masterToLocalID[m.ID] = returnedID
		} else {
			masterToLocalID[m.ID] = newID
		}
	}

	return nil
}
