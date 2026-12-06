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
	EffectiveMode       string `json:"effective_mode"` // "full_access" | "subcategories_only" | "read_only"
	Source              string `json:"source"`         // "global" | "merchant_override"
	Note                string `json:"note,omitempty"`
	ProtectAdminRoots   bool   `json:"protect_admin_roots"`
	AllowReorder        bool   `json:"allow_reorder"`
	AllowIconUpload     bool   `json:"allow_icon_upload"`
	CanCreateRoot       bool   `json:"can_create_root"`
	CanCreateSub        bool   `json:"can_create_subcategory"`
	CanEditRoot         bool   `json:"can_edit_root"`
	CanDeleteRoot       bool   `json:"can_delete_root"`
	RootCategoriesCount int64  `json:"root_categories_count"`
	SubCategoriesCount  int64  `json:"sub_categories_count"`
}

func resolveEffectiveMerchantCategoryPolicy(ctx context.Context, db *gorm.DB, merchantID uuid.UUID) EffectiveMerchantCategoryPolicy {
	res := EffectiveMerchantCategoryPolicy{
		EffectiveMode:     "full_access",
		Source:            "global",
		ProtectAdminRoots: true,
		AllowReorder:      true,
		AllowIconUpload:   true,
	}
	if db == nil {
		res.CanCreateRoot = true
		res.CanCreateSub = true
		res.CanEditRoot = true
		res.CanDeleteRoot = true
		return res
	}

	var settingRow struct {
		Value string `gorm:"column:value"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, merchantCategoryGovSettingKey).Scan(&settingRow).Error; err == nil && strings.TrimSpace(settingRow.Value) != "" {
		var parsed struct {
			DefaultMerchantMode     string `json:"default_merchant_mode"`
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
			res.ProtectAdminRoots = parsed.ProtectAdminRoots
			res.AllowReorder = parsed.AllowMerchantReorder
			res.AllowIconUpload = parsed.AllowMerchantIconUpload
		}
	}

	if merchantID != uuid.Nil {
		var ovRow struct {
			Mode string `gorm:"column:mode"`
			Note string `gorm:"column:note"`
		}
		if err := db.WithContext(ctx).Raw(`SELECT mode, COALESCE(note, '') AS note FROM merchant_category_policies WHERE merchant_id = ? LIMIT 1`, merchantID).Scan(&ovRow).Error; err == nil {
			ov := strings.ToLower(strings.TrimSpace(ovRow.Mode))
			if ov == "full_access" || ov == "subcategories_only" || ov == "read_only" {
				res.EffectiveMode = ov
				res.Source = "merchant_override"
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

	switch res.EffectiveMode {
	case "read_only":
		res.CanCreateRoot = false
		res.CanCreateSub = false
		res.CanEditRoot = false
		res.CanDeleteRoot = false
	case "subcategories_only":
		res.CanCreateRoot = false
		res.CanCreateSub = true
		res.CanEditRoot = false
		res.CanDeleteRoot = false
	default: // full_access
		res.CanCreateRoot = true
		res.CanCreateSub = true
		res.CanEditRoot = true
		res.CanDeleteRoot = true
	}
	return res
}

func isCategoryProtectedFromMerchant(cat *models.ProductCategory, pol EffectiveMerchantCategoryPolicy) bool {
	if cat == nil {
		return false
	}
	if cat.IsLockedByAdmin {
		return true
	}
	isRoot := cat.ParentID == nil || *cat.ParentID == uuid.Nil
	if isRoot && pol.EffectiveMode == "subcategories_only" {
		return true
	}
	if isRoot && pol.ProtectAdminRoots && strings.EqualFold(cat.CreatedByRole, "admin") {
		return true
	}
	return false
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
		response.Error(w, http.StatusForbidden, "অ্যাডমিন পলিসি অনুযায়ী ক্যাটাগরির ক্রম পরিবর্তন বর্তমানে বন্ধ রয়েছে।")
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
			// In subcategories_only mode, block reordering root categories if admin roots are protected
			if (cat.ParentID == nil || *cat.ParentID == uuid.Nil) && pol.EffectiveMode == "subcategories_only" && pol.ProtectAdminRoots {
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
