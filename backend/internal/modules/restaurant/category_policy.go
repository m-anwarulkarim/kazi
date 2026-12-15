package restaurant

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

const merchantCategoryGovSettingKey = "catalog:category_governance"

type EffectiveMerchantCategoryPolicy struct {
	EffectiveMode       string `json:"effective_mode"`        // "full_access" | "subcategories_only" | "read_only"
	Source              string `json:"source"`                // "global" | "country" | "merchant_override"
	Note                string `json:"note,omitempty"`
	AdminRootProtection string `json:"admin_root_protection"` // "lock_both" | "lock_delete_only" | "unlocked"
	ProtectAdminRoots   bool   `json:"protect_admin_roots"`
	AllowReorder        bool   `json:"allow_reorder"`
	AllowIconUpload     bool   `json:"allow_icon_upload"`
	CanCreateRoot       bool   `json:"can_create_root"`
	CanCreateSub        bool   `json:"can_create_subcategory"`
	CanEditRoot         bool   `json:"can_edit_root"`
	CanDeleteRoot       bool   `json:"can_delete_root"`
	CanEditAdminRoots   bool   `json:"can_edit_admin_roots"`
	CanDeleteAdminRoots bool   `json:"can_delete_admin_roots"`
	RootCategoriesCount int64  `json:"root_categories_count"`
	SubCategoriesCount  int64  `json:"sub_categories_count"`
}

func normalizePolicyRootProtection(raw string, legacyProtect bool) string {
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

func computeCategoryCapabilities(res *EffectiveMerchantCategoryPolicy) {
	res.AdminRootProtection = normalizePolicyRootProtection(res.AdminRootProtection, res.ProtectAdminRoots)
	res.ProtectAdminRoots = res.AdminRootProtection != "unlocked"

	switch res.EffectiveMode {
	case "read_only":
		res.CanCreateRoot = false
		res.CanCreateSub = false
		res.CanEditRoot = false
		res.CanDeleteRoot = false
		res.CanEditAdminRoots = false
		res.CanDeleteAdminRoots = false
	case "subcategories_only":
		res.CanCreateRoot = false
		res.CanCreateSub = true
		res.CanEditRoot = res.AdminRootProtection != "lock_both"
		res.CanDeleteRoot = res.AdminRootProtection == "unlocked"
		res.CanEditAdminRoots = res.AdminRootProtection != "lock_both"
		res.CanDeleteAdminRoots = res.AdminRootProtection == "unlocked"
	default: // full_access
		res.CanCreateRoot = true
		res.CanCreateSub = true
		res.CanEditRoot = true
		res.CanDeleteRoot = true
		res.CanEditAdminRoots = res.AdminRootProtection != "lock_both"
		res.CanDeleteAdminRoots = res.AdminRootProtection == "unlocked"
	}
}

func resolveEffectiveMerchantCategoryPolicy(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) EffectiveMerchantCategoryPolicy {
	res := EffectiveMerchantCategoryPolicy{
		EffectiveMode:       "full_access",
		Source:              "global",
		AdminRootProtection: "lock_both",
		ProtectAdminRoots:   true,
		AllowReorder:        true,
		AllowIconUpload:     true,
	}
	if db == nil {
		computeCategoryCapabilities(&res)
		return res
	}

	// 1. Global Default Policy
	var settingRow struct {
		Value string `gorm:"column:value"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, merchantCategoryGovSettingKey).Scan(&settingRow).Error; err == nil && strings.TrimSpace(settingRow.Value) != "" {
		var parsed struct {
			DefaultMerchantMode     string `json:"default_merchant_mode"`
			AdminRootProtection     string `json:"admin_root_protection"`
			ProtectAdminRoots       bool   `json:"protect_admin_roots"`
			AllowMerchantReorder    bool   `json:"allow_merchant_reorder"`
			AllowMerchantIconUpload bool   `json:"allow_merchant_icon_upload"`
		}
		parsed.ProtectAdminRoots = true
		parsed.AllowMerchantReorder = true
		parsed.AllowMerchantIconUpload = true
		if json.Unmarshal([]byte(settingRow.Value), &parsed) == nil {
			m := strings.ToLower(strings.TrimSpace(parsed.DefaultMerchantMode))
			if m == "full_access" || m == "subcategories_only" || m == "read_only" {
				res.EffectiveMode = m
			}
			res.AdminRootProtection = normalizePolicyRootProtection(parsed.AdminRootProtection, parsed.ProtectAdminRoots)
			res.ProtectAdminRoots = res.AdminRootProtection != "unlocked"
			res.AllowReorder = parsed.AllowMerchantReorder
			res.AllowIconUpload = parsed.AllowMerchantIconUpload
		}
	}

	if merchantID != uuid.Nil {
		// 2. Country Policy Override (via merchants.country_id)
		var countryPolRow struct {
			DefaultMerchantMode     string `gorm:"column:default_merchant_mode"`
			AdminRootProtection     string `gorm:"column:admin_root_protection"`
			ProtectAdminRoots       bool   `gorm:"column:protect_admin_roots"`
			AllowMerchantReorder    bool   `gorm:"column:allow_merchant_reorder"`
			AllowMerchantIconUpload bool   `gorm:"column:allow_merchant_icon_upload"`
		}
		cRes := db.WithContext(ctx).Raw(`
			SELECT ccp.default_merchant_mode, ccp.admin_root_protection, ccp.protect_admin_roots,
			       ccp.allow_merchant_reorder, ccp.allow_merchant_icon_upload
			FROM merchants m
			JOIN country_category_policies ccp ON ccp.country_id = m.country_id
			WHERE m.id = ?
			LIMIT 1
		`, merchantID).Scan(&countryPolRow)
		if cRes.Error == nil && cRes.RowsAffected > 0 {
			m := strings.ToLower(strings.TrimSpace(countryPolRow.DefaultMerchantMode))
			if m == "full_access" || m == "subcategories_only" || m == "read_only" {
				res.EffectiveMode = m
			}
			res.AdminRootProtection = normalizePolicyRootProtection(countryPolRow.AdminRootProtection, countryPolRow.ProtectAdminRoots)
			res.ProtectAdminRoots = res.AdminRootProtection != "unlocked"
			res.AllowReorder = countryPolRow.AllowMerchantReorder
			res.AllowIconUpload = countryPolRow.AllowMerchantIconUpload
			res.Source = "country"
		}

		// 3. Per-Merchant Override (highest precedence)
		var ovRow struct {
			Mode                string  `gorm:"column:mode"`
			AdminRootProtection *string `gorm:"column:admin_root_protection"`
			Note                string  `gorm:"column:note"`
		}
		if err := db.WithContext(ctx).Raw(`SELECT mode, admin_root_protection, COALESCE(note, '') AS note FROM merchant_category_policies WHERE merchant_id = ? LIMIT 1`, merchantID).Scan(&ovRow).Error; err == nil {
			ov := strings.ToLower(strings.TrimSpace(ovRow.Mode))
			if ov == "full_access" || ov == "subcategories_only" || ov == "read_only" {
				res.EffectiveMode = ov
				res.Source = "merchant_override"
			}
			if ovRow.AdminRootProtection != nil && strings.TrimSpace(*ovRow.AdminRootProtection) != "" {
				res.AdminRootProtection = normalizePolicyRootProtection(*ovRow.AdminRootProtection, res.ProtectAdminRoots)
			}
			res.Note = strings.TrimSpace(ovRow.Note)
		}

		var counts struct {
			Roots int64 `gorm:"column:roots"`
			Subs  int64 `gorm:"column:subs"`
		}
		_ = db.WithContext(ctx).Raw(`
			SELECT
				COUNT(*) FILTER (WHERE parent_id IS NULL) AS roots,
				COUNT(*) FILTER (WHERE parent_id IS NOT NULL) AS subs
			FROM product_categories
			WHERE merchant_id = ?
		`, merchantID).Scan(&counts).Error
		res.RootCategoriesCount = counts.Roots
		res.SubCategoriesCount = counts.Subs
	}

	computeCategoryCapabilities(&res)
	return res
}

func isAdminManagedRoot(cat *models.ProductCategory) bool {
	if cat == nil {
		return false
	}
	isRoot := cat.ParentID == nil || *cat.ParentID == uuid.Nil
	return isRoot && (cat.IsLockedByAdmin || strings.EqualFold(cat.CreatedByRole, "admin"))
}

// canMerchantEditCategory checks whether a merchant may edit/rename the given category.
// Under "lock_delete_only" or "unlocked", merchants may edit admin roots (unless mode is read_only).
func canMerchantEditCategory(cat *models.ProductCategory, pol EffectiveMerchantCategoryPolicy) bool {
	if cat == nil {
		return true
	}
	if pol.EffectiveMode == "read_only" {
		return false
	}
	prot := normalizePolicyRootProtection(pol.AdminRootProtection, pol.ProtectAdminRoots)
	isRoot := cat.ParentID == nil || *cat.ParentID == uuid.Nil
	if isAdminManagedRoot(cat) {
		return prot != "lock_both"
	}
	if cat.IsLockedByAdmin {
		return prot != "lock_both"
	}
	if isRoot && pol.EffectiveMode == "subcategories_only" {
		return prot != "lock_both"
	}
	return true
}

// canMerchantDeleteCategory checks whether a merchant may delete the given category.
// Both "lock_both" and "lock_delete_only" prevent deleting admin-created or locked roots.
func canMerchantDeleteCategory(cat *models.ProductCategory, pol EffectiveMerchantCategoryPolicy) bool {
	if cat == nil {
		return true
	}
	if pol.EffectiveMode == "read_only" {
		return false
	}
	prot := normalizePolicyRootProtection(pol.AdminRootProtection, pol.ProtectAdminRoots)
	isRoot := cat.ParentID == nil || *cat.ParentID == uuid.Nil
	if isAdminManagedRoot(cat) || cat.IsLockedByAdmin {
		return prot == "unlocked"
	}
	if isRoot && pol.EffectiveMode == "subcategories_only" {
		return prot == "unlocked"
	}
	return true
}

func (h *RestaurantHandler) GetMyCategoryPolicy(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pol := resolveEffectiveMerchantCategoryPolicy(r.Context(), h.service.GetDB(), mid)
	response.Success(w, http.StatusOK, "Category policy retrieved", pol)
}

func (h *RestaurantHandler) ReorderMerchantCategories(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	db := h.service.GetDB()
	pol := resolveEffectiveMerchantCategoryPolicy(r.Context(), db, mid)
	if pol.EffectiveMode == "read_only" || !pol.AllowReorder {
		response.Error(w, http.StatusForbidden, "Category reordering is currently disabled by admin policy.")
		return
	}

	var req struct {
		Items []struct {
			ID        uuid.UUID `json:"id"`
			SortOrder int       `json:"sort_order"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Items) == 0 {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}

	err = db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, it := range req.Items {
			if it.ID == uuid.Nil {
				continue
			}
			var cat models.ProductCategory
			if err := tx.Where("id = ? AND merchant_id = ?", it.ID, mid).First(&cat).Error; err != nil {
				continue
			}
			if (cat.ParentID == nil || *cat.ParentID == uuid.Nil) && pol.EffectiveMode == "subcategories_only" && pol.AdminRootProtection == "lock_both" {
				continue
			}
			if err := tx.Exec(`UPDATE product_categories SET sort_order = ? WHERE id = ? AND merchant_id = ?`, it.SortOrder, it.ID, mid).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		restoFixFail(w, "ReorderMerchantCategories", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Categories reordered", nil)
}
