package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"sync"

	"gorm.io/gorm"
)

var catGovSchemaOnce sync.Once

const categoryGovernanceSettingKey = "catalog:category_governance"

type CategoryGovernancePolicy struct {
	// "full_access" | "subcategories_only" | "read_only"
	DefaultMerchantMode string `json:"default_merchant_mode"`
	// "lock_both" | "lock_delete_only" | "unlocked"
	AdminRootProtection     string     `json:"admin_root_protection"`
	ProtectAdminRoots       bool       `json:"protect_admin_roots"`
	AllowMerchantReorder    bool       `json:"allow_merchant_reorder"`
	AllowMerchantIconUpload bool       `json:"allow_merchant_icon_upload"`
	CountryID               *uuid.UUID `json:"country_id,omitempty"`
	InheritedFromGlobal     bool       `json:"inherited_from_global,omitempty"`
	ResetToGlobal           bool       `json:"reset_to_global,omitempty"`
}

type CountryCategoryPolicySummary struct {
	CountryID           uuid.UUID `json:"country_id"`
	CountryCode         string    `json:"country_code"`
	CountryName         string    `json:"country_name"`
	DefaultMerchantMode string    `json:"default_merchant_mode"`
	AdminRootProtection string    `json:"admin_root_protection"`
}

type MerchantCategoryGovernanceItem struct {
	MerchantID      uuid.UUID  `json:"merchant_id"`
	BusinessName    string     `json:"business_name"`
	BusinessType    string     `json:"business_type"`
	CountryID       *uuid.UUID `json:"country_id,omitempty"`
	CountryCode     string     `json:"country_code,omitempty"`
	Status          string     `json:"status"`
	OverrideMode    string     `json:"override_mode"`  // inherit | full_access | subcategories_only | read_only
	EffectiveMode   string     `json:"effective_mode"` // full_access | subcategories_only | read_only
	EffectiveSource string     `json:"effective_source"` // merchant_override | country | global
	Note            string     `json:"note"`
	RootCount       int64      `json:"root_count"`
	SubCount        int64      `json:"sub_count"`
	LockedCount     int64      `json:"locked_count"`
	UpdatedAt       *string    `json:"updated_at,omitempty"`
}

type CategoryGovernanceOverview struct {
	Policy          CategoryGovernancePolicy         `json:"policy"`
	GlobalPolicy    CategoryGovernancePolicy         `json:"global_policy"`
	CountryPolicies []CountryCategoryPolicySummary   `json:"country_policies"`
	Merchants       []MerchantCategoryGovernanceItem `json:"merchants"`
}

type RootTemplateSeed struct {
	Name   string `json:"name"`
	NameBn string `json:"name_bn"`
	Icon   string `json:"icon_url,omitempty"`
}

type PushRootCategoriesRequest struct {
	TargetScope string             `json:"target_scope"` // "single" | "vertical" | "all"
	MerchantID  *uuid.UUID         `json:"merchant_id,omitempty"`
	Vertical    string             `json:"vertical,omitempty"` // "food" | "grocery_mart" | "pharmacy"
	LockRoots   bool               `json:"lock_roots"`
	Categories  []RootTemplateSeed `json:"categories"`
}

func normalizeAdminRootProtection(raw string, legacyProtect bool) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "lock_both", "lock_delete_only", "unlocked":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		if legacyProtect {
			return "lock_both"
		}
		return "unlocked"
	}
}

func defaultCategoryGovernancePolicy() CategoryGovernancePolicy {
	return CategoryGovernancePolicy{
		DefaultMerchantMode:     "full_access",
		AdminRootProtection:     "lock_both",
		ProtectAdminRoots:       true,
		AllowMerchantReorder:    true,
		AllowMerchantIconUpload: true,
	}
}

func normalizeMerchantCategoryMode(raw string, allowInherit bool) string {
	m := strings.ToLower(strings.TrimSpace(raw))
	switch m {
	case "full_access", "subcategories_only", "read_only":
		return m
	case "inherit":
		if allowInherit {
			return "inherit"
		}
	}
	if allowInherit {
		return "inherit"
	}
	return "full_access"
}

func ensureCategoryGovernanceSchema(db *gorm.DB) {
	if db == nil {
		return
	}
	catGovSchemaOnce.Do(func() {
		_ = db.Exec(`ALTER TABLE product_categories ADD COLUMN IF NOT EXISTS created_by_role VARCHAR(20) NOT NULL DEFAULT 'merchant'`).Error
		_ = db.Exec(`ALTER TABLE product_categories ADD COLUMN IF NOT EXISTS is_locked_by_admin BOOLEAN NOT NULL DEFAULT false`).Error
		_ = db.Exec(`
			CREATE TABLE IF NOT EXISTS merchant_category_policies (
				merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
				mode VARCHAR(30) NOT NULL DEFAULT 'inherit',
				admin_root_protection VARCHAR(24),
				note TEXT,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)
		`).Error
		_ = db.Exec(`ALTER TABLE merchant_category_policies ADD COLUMN IF NOT EXISTS admin_root_protection VARCHAR(24)`).Error
		_ = db.Exec(`
			CREATE TABLE IF NOT EXISTS country_category_policies (
				country_id UUID PRIMARY KEY REFERENCES countries(id) ON DELETE CASCADE,
				default_merchant_mode VARCHAR(32) NOT NULL DEFAULT 'full_access',
				admin_root_protection VARCHAR(24) NOT NULL DEFAULT 'lock_both',
				protect_admin_roots BOOLEAN NOT NULL DEFAULT true,
				allow_merchant_reorder BOOLEAN NOT NULL DEFAULT true,
				allow_merchant_icon_upload BOOLEAN NOT NULL DEFAULT true,
				updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)
		`).Error
	})
}

func loadCategoryGovernancePolicy(ctx context.Context, db *gorm.DB) CategoryGovernancePolicy {
	pol := defaultCategoryGovernancePolicy()
	if db == nil {
		return pol
	}
	var row struct {
		Value string `gorm:"column:value"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, categoryGovernanceSettingKey).Scan(&row).Error; err == nil && strings.TrimSpace(row.Value) != "" {
		_ = json.Unmarshal([]byte(row.Value), &pol)
	}
	pol.DefaultMerchantMode = normalizeMerchantCategoryMode(pol.DefaultMerchantMode, false)
	pol.AdminRootProtection = normalizeAdminRootProtection(pol.AdminRootProtection, pol.ProtectAdminRoots)
	pol.ProtectAdminRoots = pol.AdminRootProtection != "unlocked"
	return pol
}

func loadCountryCategoryGovernancePolicy(ctx context.Context, db *gorm.DB, countryID uuid.UUID, globalPol CategoryGovernancePolicy) CategoryGovernancePolicy {
	out := globalPol
	out.CountryID = &countryID
	out.InheritedFromGlobal = true
	if db == nil || countryID == uuid.Nil {
		return out
	}
	var row struct {
		DefaultMerchantMode     string `gorm:"column:default_merchant_mode"`
		AdminRootProtection     string `gorm:"column:admin_root_protection"`
		ProtectAdminRoots       bool   `gorm:"column:protect_admin_roots"`
		AllowMerchantReorder    bool   `gorm:"column:allow_merchant_reorder"`
		AllowMerchantIconUpload bool   `gorm:"column:allow_merchant_icon_upload"`
	}
	res := db.WithContext(ctx).Raw(`
		SELECT default_merchant_mode, admin_root_protection, protect_admin_roots, allow_merchant_reorder, allow_merchant_icon_upload
		FROM country_category_policies
		WHERE country_id = ?
		LIMIT 1
	`, countryID).Scan(&row)
	if res.Error == nil && res.RowsAffected > 0 {
		out.DefaultMerchantMode = normalizeMerchantCategoryMode(row.DefaultMerchantMode, false)
		out.AdminRootProtection = normalizeAdminRootProtection(row.AdminRootProtection, row.ProtectAdminRoots)
		out.ProtectAdminRoots = out.AdminRootProtection != "unlocked"
		out.AllowMerchantReorder = row.AllowMerchantReorder
		out.AllowMerchantIconUpload = row.AllowMerchantIconUpload
		out.InheritedFromGlobal = false
	}
	return out
}

func saveCategoryGovernancePolicy(ctx context.Context, db *gorm.DB, pol CategoryGovernancePolicy) error {
	pol.DefaultMerchantMode = normalizeMerchantCategoryMode(pol.DefaultMerchantMode, false)
	pol.AdminRootProtection = normalizeAdminRootProtection(pol.AdminRootProtection, pol.ProtectAdminRoots)
	pol.ProtectAdminRoots = pol.AdminRootProtection != "unlocked"
	if pol.CountryID != nil && *pol.CountryID != uuid.Nil {
		if pol.ResetToGlobal {
			return db.WithContext(ctx).Exec(`DELETE FROM country_category_policies WHERE country_id = ?`, *pol.CountryID).Error
		}
		return db.WithContext(ctx).Exec(`
			INSERT INTO country_category_policies (
				country_id, default_merchant_mode, admin_root_protection, protect_admin_roots,
				allow_merchant_reorder, allow_merchant_icon_upload, updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?, now())
			ON CONFLICT (country_id) DO UPDATE SET
				default_merchant_mode = EXCLUDED.default_merchant_mode,
				admin_root_protection = EXCLUDED.admin_root_protection,
				protect_admin_roots = EXCLUDED.protect_admin_roots,
				allow_merchant_reorder = EXCLUDED.allow_merchant_reorder,
				allow_merchant_icon_upload = EXCLUDED.allow_merchant_icon_upload,
				updated_at = now()
		`, *pol.CountryID, pol.DefaultMerchantMode, pol.AdminRootProtection, pol.ProtectAdminRoots, pol.AllowMerchantReorder, pol.AllowMerchantIconUpload).Error
	}
	pol.CountryID = nil
	pol.InheritedFromGlobal = false
	pol.ResetToGlobal = false
	raw, err := json.Marshal(pol)
	if err != nil {
		return err
	}
	return db.WithContext(ctx).Exec(`
		INSERT INTO system_settings (key, value, description, updated_at)
		VALUES (?, ?, 'Master category permission governance policy for merchants', now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, categoryGovernanceSettingKey, string(raw)).Error
}

func (h *AdminHandler) GetCategoryGovernance(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ensureCategoryGovernanceSchema(db)
	ctx := r.Context()

	globalPol := loadCategoryGovernancePolicy(ctx, db)
	activePol := globalPol
	var filterCountryID *uuid.UUID
	if rawCid := strings.TrimSpace(r.URL.Query().Get("country_id")); rawCid != "" && !strings.EqualFold(rawCid, "global") && !strings.EqualFold(rawCid, "all") {
		if cid, err := uuid.Parse(rawCid); err == nil && cid != uuid.Nil {
			filterCountryID = &cid
			activePol = loadCountryCategoryGovernancePolicy(ctx, db, cid, globalPol)
		}
	}

	var countryPols []CountryCategoryPolicySummary
	_ = db.WithContext(ctx).Raw(`
		SELECT ccp.country_id, COALESCE(c.code, '') AS country_code, COALESCE(c.name, '') AS country_name,
		       ccp.default_merchant_mode, ccp.admin_root_protection
		FROM country_category_policies ccp
		LEFT JOIN countries c ON c.id = ccp.country_id
		ORDER BY c.name ASC
	`).Scan(&countryPols).Error
	if countryPols == nil {
		countryPols = []CountryCategoryPolicySummary{}
	}
	countryModeMap := make(map[uuid.UUID]string, len(countryPols))
	for _, cp := range countryPols {
		countryModeMap[cp.CountryID] = normalizeMerchantCategoryMode(cp.DefaultMerchantMode, false)
	}

	type scanRow struct {
		MerchantID   uuid.UUID  `gorm:"column:merchant_id"`
		BusinessName string     `gorm:"column:business_name"`
		BusinessType string     `gorm:"column:business_type"`
		CountryID    *uuid.UUID `gorm:"column:country_id"`
		CountryCode  string     `gorm:"column:country_code"`
		Status       string     `gorm:"column:status"`
		OverrideMode string     `gorm:"column:override_mode"`
		Note         string     `gorm:"column:note"`
		UpdatedAt    *time.Time `gorm:"column:updated_at"`
		RootCount    int64      `gorm:"column:root_count"`
		SubCount     int64      `gorm:"column:sub_count"`
		LockedCount  int64      `gorm:"column:locked_count"`
	}
	var rows []scanRow
	querySQL := `
		SELECT
			m.id AS merchant_id,
			m.business_name,
			COALESCE(m.business_type, 'restaurant') AS business_type,
			m.country_id,
			COALESCE(c.code, '') AS country_code,
			COALESCE(m.status, 'active') AS status,
			COALESCE(mcp.mode, 'inherit') AS override_mode,
			COALESCE(mcp.note, '') AS note,
			mcp.updated_at,
			COUNT(pc.id) FILTER (WHERE pc.parent_id IS NULL) AS root_count,
			COUNT(pc.id) FILTER (WHERE pc.parent_id IS NOT NULL) AS sub_count,
			COUNT(pc.id) FILTER (WHERE COALESCE(pc.is_locked_by_admin, false) = true) AS locked_count
		FROM merchants m
		LEFT JOIN countries c ON c.id = m.country_id
		LEFT JOIN merchant_category_policies mcp ON mcp.merchant_id = m.id
		LEFT JOIN product_categories pc ON pc.merchant_id = m.id
		WHERE m.deleted_at IS NULL
	`
	var args []interface{}
	if filterCountryID != nil {
		querySQL += ` AND m.country_id = ?`
		args = append(args, *filterCountryID)
	}
	querySQL += `
		GROUP BY m.id, m.business_name, m.business_type, m.country_id, c.code, m.status, mcp.mode, mcp.note, mcp.updated_at
		ORDER BY
			CASE WHEN COALESCE(mcp.mode, 'inherit') != 'inherit' THEN 0 ELSE 1 END ASC,
			m.business_name ASC
	`
	if err := db.WithContext(ctx).Raw(querySQL, args...).Scan(&rows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load category governance", err.Error())
		return
	}

	items := make([]MerchantCategoryGovernanceItem, 0, len(rows))
	for _, row := range rows {
		ov := normalizeMerchantCategoryMode(row.OverrideMode, true)
		eff := globalPol.DefaultMerchantMode
		effSource := "global"
		if row.CountryID != nil {
			if cm, ok := countryModeMap[*row.CountryID]; ok {
				eff = cm
				effSource = "country"
			}
		}
		if ov != "inherit" {
			eff = ov
			effSource = "merchant_override"
		}
		var updStr *string
		if row.UpdatedAt != nil {
			s := row.UpdatedAt.UTC().Format(time.RFC3339)
			updStr = &s
		}
		items = append(items, MerchantCategoryGovernanceItem{
			MerchantID:      row.MerchantID,
			BusinessName:    row.BusinessName,
			BusinessType:    row.BusinessType,
			CountryID:       row.CountryID,
			CountryCode:     row.CountryCode,
			Status:          row.Status,
			OverrideMode:    ov,
			EffectiveMode:   eff,
			EffectiveSource: effSource,
			Note:            row.Note,
			RootCount:       row.RootCount,
			SubCount:        row.SubCount,
			LockedCount:     row.LockedCount,
			UpdatedAt:       updStr,
		})
	}

	response.Success(w, http.StatusOK, "Category governance loaded", CategoryGovernanceOverview{
		Policy:          activePol,
		GlobalPolicy:    globalPol,
		CountryPolicies: countryPols,
		Merchants:       items,
	})
}

func (h *AdminHandler) UpdateCategoryGovernance(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ensureCategoryGovernanceSchema(db)

	var req CategoryGovernancePolicy
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if req.CountryID == nil {
		if rawCid := strings.TrimSpace(r.URL.Query().Get("country_id")); rawCid != "" && !strings.EqualFold(rawCid, "global") {
			if cid, err := uuid.Parse(rawCid); err == nil && cid != uuid.Nil {
				req.CountryID = &cid
			}
		}
	}
	req.DefaultMerchantMode = normalizeMerchantCategoryMode(req.DefaultMerchantMode, false)
	req.AdminRootProtection = normalizeAdminRootProtection(req.AdminRootProtection, req.ProtectAdminRoots)
	req.ProtectAdminRoots = req.AdminRootProtection != "unlocked"
	if err := saveCategoryGovernancePolicy(r.Context(), db, req); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save category governance policy", err.Error())
		return
	}
	if req.CountryID != nil && *req.CountryID != uuid.Nil && req.ResetToGlobal {
		globalPol := loadCategoryGovernancePolicy(r.Context(), db)
		out := loadCountryCategoryGovernancePolicy(r.Context(), db, *req.CountryID, globalPol)
		response.Success(w, http.StatusOK, "Country policy reset to Global Default", out)
		return
	}
	response.Success(w, http.StatusOK, "Category governance policy updated", req)
}

func (h *AdminHandler) UpdateMerchantCategoryOverride(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ensureCategoryGovernanceSchema(db)

	mid, err := uuid.Parse(chi.URLParam(r, "merchantId"))
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid merchant ID")
		return
	}
	var req struct {
		Mode string `json:"mode"`
		Note string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	mode := normalizeMerchantCategoryMode(req.Mode, true)
	note := strings.TrimSpace(req.Note)

	if mode == "inherit" && note == "" {
		_ = db.WithContext(r.Context()).Exec(`DELETE FROM merchant_category_policies WHERE merchant_id = ?`, mid).Error
	} else {
		if err := db.WithContext(r.Context()).Exec(`
			INSERT INTO merchant_category_policies (merchant_id, mode, note, updated_at)
			VALUES (?, ?, ?, now())
			ON CONFLICT (merchant_id) DO UPDATE SET
				mode = EXCLUDED.mode,
				note = EXCLUDED.note,
				updated_at = now()
		`, mid, mode, note).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update merchant override", err.Error())
			return
		}
	}

	pol := loadCategoryGovernancePolicy(r.Context(), db)
	eff := pol.DefaultMerchantMode
	if mode != "inherit" {
		eff = mode
	}
	response.Success(w, http.StatusOK, "Merchant category permission updated", map[string]interface{}{
		"merchant_id":    mid,
		"override_mode":  mode,
		"effective_mode": eff,
		"note":           note,
	})
}

func (h *AdminHandler) ToggleStoreCategoryLock(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ensureCategoryGovernanceSchema(db)

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || id == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var cat models.ProductCategory
	if err := db.WithContext(r.Context()).Where("id = ?", id).First(&cat).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Category not found")
		return
	}
	nextLock := !cat.IsLockedByAdmin
	if err := db.WithContext(r.Context()).Exec(`
		UPDATE product_categories SET is_locked_by_admin = ? WHERE id = ?
	`, nextLock, id).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update category lock", err.Error())
		return
	}
	cat.IsLockedByAdmin = nextLock
	response.Success(w, http.StatusOK, "Category lock updated", cat)
}

func (h *AdminHandler) ReorderStoreCategories(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	var req StoreCategoryReorderInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	err := db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, it := range req.Items {
			if err := tx.Exec(`UPDATE product_categories SET sort_order = ? WHERE id = ?`, it.SortOrder, it.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to reorder categories", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Categories reordered", nil)
}

func (h *AdminHandler) PushRootCategoriesToStores(w http.ResponseWriter, r *http.Request) {
	db := h.db()
	ensureCategoryGovernanceSchema(db)
	ctx := r.Context()

	var req PushRootCategoriesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	cleanCats := make([]RootTemplateSeed, 0, len(req.Categories))
	for _, c := range req.Categories {
		n := strings.TrimSpace(c.Name)
		if len(n) >= 2 {
			cleanCats = append(cleanCats, RootTemplateSeed{
				Name:   n,
				NameBn: strings.TrimSpace(c.NameBn),
				Icon:   strings.TrimSpace(c.Icon),
			})
		}
	}
	if len(cleanCats) == 0 {
		response.Error(w, http.StatusBadRequest, "At least one root category name is required")
		return
	}

	var merchantIDs []uuid.UUID
	scope := strings.ToLower(strings.TrimSpace(req.TargetScope))
	switch scope {
	case "single":
		if req.MerchantID == nil || *req.MerchantID == uuid.Nil {
			response.Error(w, http.StatusBadRequest, "merchant_id is required for single store push")
			return
		}
		merchantIDs = []uuid.UUID{*req.MerchantID}
	case "vertical":
		v := strings.ToLower(strings.TrimSpace(req.Vertical))
		q := db.WithContext(ctx).Table("merchants").Select("id").Where("deleted_at IS NULL")
		switch v {
		case "grocery_mart", "grocery":
			q = q.Where("business_type IN ('grocery_mart', 'grocery', 'supermarket')")
		case "pharmacy":
			q = q.Where("business_type = 'pharmacy'")
		default:
			q = q.Where("COALESCE(business_type, 'restaurant') IN ('restaurant', 'food', 'cloud_kitchen', 'bakery', 'cafe')")
		}
		if err := q.Scan(&merchantIDs).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to find target stores", err.Error())
			return
		}
	case "all":
		if err := db.WithContext(ctx).Table("merchants").Select("id").Where("deleted_at IS NULL").Scan(&merchantIDs).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to find stores", err.Error())
			return
		}
	default:
		response.Error(w, http.StatusBadRequest, "Invalid target_scope (expected single, vertical, or all)")
		return
	}

	createdCount := 0
	skippedCount := 0
	helperRepo := &adminRepo{db: db}

	for _, mid := range merchantIDs {
		var maxSort int
		_ = db.WithContext(ctx).Raw(`SELECT COALESCE(MAX(sort_order), 0) FROM product_categories WHERE merchant_id = ? AND parent_id IS NULL`, mid).Scan(&maxSort).Error

		for _, seed := range cleanCats {
			var existingID uuid.UUID
			_ = db.WithContext(ctx).Raw(`
				SELECT id FROM product_categories
				WHERE merchant_id = ? AND parent_id IS NULL AND LOWER(TRIM(name)) = LOWER(TRIM(?))
				LIMIT 1
			`, mid, seed.Name).Scan(&existingID).Error

			if existingID != uuid.Nil {
				if req.LockRoots {
					_ = db.WithContext(ctx).Exec(`
						UPDATE product_categories SET is_locked_by_admin = true, created_by_role = 'admin' WHERE id = ?
					`, existingID).Error
				}
				skippedCount++
				continue
			}

			maxSort++
			slug := helperRepo.ensureUniqueStoreCategorySlug(ctx, mid, seed.Name, nil)
			cat := &models.ProductCategory{
				ID:              uuid.New(),
				MerchantID:      mid,
				Name:            seed.Name,
				NameBn:          nullIfEmptyString(seed.NameBn),
				Slug:            &slug,
				IconURL:         nullIfEmptyString(seed.Icon),
				SortOrder:       maxSort,
				IsActive:        true,
				CreatedByRole:   "admin",
				IsLockedByAdmin: req.LockRoots,
			}
			if err := db.WithContext(ctx).Create(cat).Error; err == nil {
				createdCount++
			}
		}
	}

	response.Success(w, http.StatusOK, fmt.Sprintf("Created %d root categories across %d stores", createdCount, len(merchantIDs)), map[string]interface{}{
		"stores_targeted": len(merchantIDs),
		"created_count":   createdCount,
		"skipped_count":   skippedCount,
	})
}
