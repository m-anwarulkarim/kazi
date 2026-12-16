package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/shared/catalogcfg"
	"github.com/kazi/delivery-platform/internal/shared/geozone"
	"github.com/kazi/delivery-platform/internal/shared/localize"
	"github.com/kazi/delivery-platform/internal/shared/tablebooking"
	"gorm.io/gorm"
)

func validateStoreBusinessType(ctx context.Context, db *gorm.DB, slug string) error {
	clean := strings.ToLower(strings.TrimSpace(slug))
	if clean == "" {
		return newAdminUserErr(http.StatusBadRequest, "invalid_business_type", "Business type is required")
	}
	var svcCount int64
	if err := db.WithContext(ctx).Table("services").
		Where("LOWER(slug) = ? AND deleted_at IS NULL", clean).
		Count(&svcCount).Error; err == nil && svcCount > 0 {
		return nil
	}
	var btCount int64
	if err := db.WithContext(ctx).Table("business_types").
		Where("LOWER(slug) = ?", clean).
		Count(&btCount).Error; err == nil && btCount > 0 {
		return nil
	}
	return newAdminUserErr(http.StatusBadRequest, "invalid_business_type", fmt.Sprintf("Unknown business type %q. Create it under Services or Business Types first.", clean))
}

func sanitizeBusinessModels(in []string) (models.StringArr, error) {
	if len(in) == 0 {
		return models.StringArr{"B2C"}, nil
	}
	seen := make(map[string]bool, 4)
	out := make(models.StringArr, 0, len(in))
	for _, raw := range in {
		v := strings.ToUpper(strings.TrimSpace(raw))
		if v == "" {
			continue
		}
		switch v {
		case "B2B", "B2C", "C2C", "D2C":
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		default:
			return nil, fmt.Errorf("invalid business_model %q: must be B2B, B2C, C2C, or D2C", raw)
		}
	}
	if len(out) == 0 {
		return models.StringArr{"B2C"}, nil
	}
	return out, nil
}

func resolveAdminCODFields(enabled *bool, status string) (codEnabled bool, codStatus string, hasUpdate bool, err error) {
	st := strings.ToLower(strings.TrimSpace(status))
	if st != "" {
		switch st {
		case "disabled", "pending_approval", "approved", "rejected":
		default:
			return false, "", false, fmt.Errorf("invalid cod_status %q", status)
		}
	}
	if enabled == nil && st == "" {
		return false, "disabled", false, nil
	}
	hasUpdate = true
	if enabled != nil {
		codEnabled = *enabled
		if st == "" {
			if codEnabled {
				codStatus = "approved"
			} else {
				codStatus = "disabled"
			}
		} else {
			codStatus = st
		}
		return codEnabled, codStatus, true, nil
	}
	codStatus = st
	codEnabled = (st == "approved")
	return codEnabled, codStatus, true, nil
}

func slugifyAdmin(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "&", " and ")
	var b strings.Builder
	prevDash := false
	for _, ch := range s {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "item"
	}
	if len(out) > 85 {
		out = strings.TrimRight(out[:85], "-")
	}
	return out
}

func nullIfEmptyString(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func (r *adminRepo) ensureUniqueSlug(ctx context.Context, table, base string, excludeID *uuid.UUID) string {
	slug := slugifyAdmin(base)
	candidate := slug
	for attempt := 0; attempt < 10; attempt++ {
		var cnt int64
		q := r.db.WithContext(ctx).Table(table).Where("slug = ?", candidate)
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

// ── Global Store Categories (merchant_categories) ───────────────────────────

func (r *adminRepo) GetGlobalCategories(ctx context.Context) ([]GlobalCategoryItem, error) {
	return r.GetGlobalCategoriesFiltered(ctx, GlobalCategoryFilter{TaxonomyType: "category"})
}

func (r *adminRepo) GetGlobalCategoriesFiltered(ctx context.Context, filter GlobalCategoryFilter) ([]GlobalCategoryItem, error) {
	nestedEnabled := catalogcfg.IsNestedCuisinesEnabled(ctx, r.db)
	var conds []string
	var args []interface{}
	if !nestedEnabled && filter.TaxonomyType == "cuisine" {
		conds = append(conds, "mc.parent_id IS NULL")
	}
	if tt := strings.ToLower(strings.TrimSpace(filter.TaxonomyType)); tt == "category" || tt == "cuisine" {
		conds = append(conds, "COALESCE(mc.taxonomy_type, 'category') = ?")
		args = append(args, tt)
	}
	if v := strings.ToLower(strings.TrimSpace(filter.Vertical)); v != "" {
		conds = append(conds, "(LOWER(mc.vertical) = ? OR LOWER(COALESCE(v.slug, '')) = ?)")
		args = append(args, v, v)
	}
	if sv := strings.ToLower(strings.TrimSpace(filter.ServiceSlug)); sv != "" {
		conds = append(conds, "LOWER(COALESCE(sv.slug, '')) = ?")
		args = append(args, sv)
	}
	whereClause := ""
	if len(conds) > 0 {
		whereClause = "WHERE " + strings.Join(conds, " AND ")
	}
	var items []GlobalCategoryItem
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			mc.id,
			mc.parent_id,
			mc.name,
			COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug,
			COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.description, '') AS description,
			COALESCE(mc.description_bn, '') AS description_bn,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_active, true) AS is_active,
			COALESCE(mc.is_featured, false) AS is_featured,
			mc.vertical,
			COALESCE(mc.taxonomy_type, 'category') AS taxonomy_type,
			mc.country_id,
			COALESCE(ctry.code, '') AS country_code,
			mc.vertical_id,
			COALESCE(v.name, '') AS vertical_name,
			mc.service_id,
			COALESCE(to_jsonb(mc.service_ids), '[]'::jsonb) AS service_ids,
			COALESCE(sv.name, '') AS service_name,
			COALESCE(mc.allow_merchant_subcategories, true) AS allow_merchant_subcategories,
			COALESCE(mc.is_locked_by_admin, true) AS is_locked_by_admin,
			COALESCE(mc.meta_title, '') AS meta_title,
			COALESCE(mc.meta_description, '') AS meta_description,
			COALESCE(to_jsonb(mc.meta_keywords), '[]'::jsonb) AS meta_keywords,
			COALESCE(mc.filter_attributes, '[]'::jsonb) AS filter_attributes,
			COALESCE(mc.translations, '{}'::jsonb) AS translations,
			COALESCE(cnt.store_count, 0) AS store_count
		FROM merchant_categories mc
		LEFT JOIN countries ctry ON ctry.id = mc.country_id
		LEFT JOIN verticals v ON v.id = mc.vertical_id
		LEFT JOIN services sv ON sv.id = mc.service_id
		LEFT JOIN (
			SELECT mcm.category_id, COUNT(DISTINCT m.id) AS store_count
			FROM merchant_category_map mcm
			JOIN merchants m ON m.id = mcm.merchant_id AND m.deleted_at IS NULL
			GROUP BY mcm.category_id
		) cnt ON cnt.category_id = mc.id
		` + whereClause + `
		ORDER BY mc.sort_order ASC, mc.name ASC
	`, args...).Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []GlobalCategoryItem{}
	}
	// Attach suggested categories if table exists
	type sugRow struct {
		CuisineID      uuid.UUID `gorm:"column:cuisine_id"`
		CategoryName   string    `gorm:"column:category_name"`
		CategoryNameBn string    `gorm:"column:category_name_bn"`
		SortOrder      int       `gorm:"column:sort_order"`
	}
	var sugs []sugRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT cuisine_id, category_name, COALESCE(category_name_bn, '') AS category_name_bn, sort_order
		FROM cuisine_category_suggestions
		ORDER BY sort_order ASC, category_name ASC
	`).Scan(&sugs).Error; err == nil && len(sugs) > 0 {
		sugMap := make(map[uuid.UUID][]CuisineSuggestionInput)
		for _, s := range sugs {
			sugMap[s.CuisineID] = append(sugMap[s.CuisineID], CuisineSuggestionInput{
				CategoryName:   s.CategoryName,
				CategoryNameBn: s.CategoryNameBn,
				SortOrder:      s.SortOrder,
			})
		}
		for i := range items {
			if list, ok := sugMap[items[i].ID]; ok {
				items[i].SuggestedCategories = list
			}
		}
	}
	return buildGlobalCategoryTree(items), nil
}

func buildGlobalCategoryTree(flat []GlobalCategoryItem) []GlobalCategoryItem {
	if len(flat) == 0 {
		return []GlobalCategoryItem{}
	}
	byID := make(map[uuid.UUID]GlobalCategoryItem, len(flat))
	for _, it := range flat {
		it.Children = nil
		byID[it.ID] = it
	}
	childrenMap := make(map[uuid.UUID][]uuid.UUID)
	var roots []uuid.UUID
	for _, it := range flat {
		if it.ParentID == nil || *it.ParentID == uuid.Nil || *it.ParentID == it.ID {
			roots = append(roots, it.ID)
			continue
		}
		if _, exists := byID[*it.ParentID]; exists {
			childrenMap[*it.ParentID] = append(childrenMap[*it.ParentID], it.ID)
		} else {
			roots = append(roots, it.ID)
		}
	}

	visited := make(map[uuid.UUID]bool, len(flat))
	var materialize func(id uuid.UUID) (GlobalCategoryItem, bool)
	materialize = func(id uuid.UUID) (GlobalCategoryItem, bool) {
		if visited[id] {
			return GlobalCategoryItem{}, false
		}
		visited[id] = true
		node, ok := byID[id]
		if !ok {
			return GlobalCategoryItem{}, false
		}
		kidIDs := childrenMap[id]
		if len(kidIDs) > 0 {
			kids := make([]GlobalCategoryItem, 0, len(kidIDs))
			for _, kidID := range kidIDs {
				if child, childOK := materialize(kidID); childOK {
					kids = append(kids, child)
				}
			}
			node.Children = kids
		}
		return node, true
	}

	result := make([]GlobalCategoryItem, 0, len(roots))
	for _, id := range roots {
		if node, ok := materialize(id); ok {
			result = append(result, node)
		}
	}
	// Surface any cyclic nodes that were not reachable from roots
	for _, it := range flat {
		if !visited[it.ID] {
			if node, ok := materialize(it.ID); ok {
				node.ParentID = nil
				result = append(result, node)
			}
		}
	}
	return result
}

func (r *adminRepo) GetGlobalCategoryByID(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error) {
	var item GlobalCategoryItem
	res := r.db.WithContext(ctx).Raw(`
		SELECT
			mc.id,
			mc.parent_id,
			mc.name,
			COALESCE(mc.name_bn, '') AS name_bn,
			mc.slug,
			COALESCE(mc.icon_url, '') AS icon_url,
			COALESCE(mc.cover_url, '') AS cover_url,
			COALESCE(mc.description, '') AS description,
			COALESCE(mc.description_bn, '') AS description_bn,
			COALESCE(mc.color_hex, '') AS color_hex,
			COALESCE(mc.sort_order, 0) AS sort_order,
			COALESCE(mc.is_active, true) AS is_active,
			COALESCE(mc.is_featured, false) AS is_featured,
			mc.vertical,
			COALESCE(mc.taxonomy_type, 'category') AS taxonomy_type,
			mc.country_id,
			COALESCE(ctry.code, '') AS country_code,
			mc.vertical_id,
			COALESCE(v.name, '') AS vertical_name,
			mc.service_id,
			COALESCE(to_jsonb(mc.service_ids), '[]'::jsonb) AS service_ids,
			COALESCE(sv.name, '') AS service_name,
			COALESCE(mc.allow_merchant_subcategories, true) AS allow_merchant_subcategories,
			COALESCE(mc.is_locked_by_admin, true) AS is_locked_by_admin,
			COALESCE(mc.meta_title, '') AS meta_title,
			COALESCE(mc.meta_description, '') AS meta_description,
			COALESCE(to_jsonb(mc.meta_keywords), '[]'::jsonb) AS meta_keywords,
			COALESCE(mc.filter_attributes, '[]'::jsonb) AS filter_attributes,
			COALESCE(mc.translations, '{}'::jsonb) AS translations,
			COALESCE(cnt.store_count, 0) AS store_count
		FROM merchant_categories mc
		LEFT JOIN countries ctry ON ctry.id = mc.country_id
		LEFT JOIN verticals v ON v.id = mc.vertical_id
		LEFT JOIN services sv ON sv.id = mc.service_id
		LEFT JOIN (
			SELECT mcm.category_id, COUNT(DISTINCT m.id) AS store_count
			FROM merchant_category_map mcm
			JOIN merchants m ON m.id = mcm.merchant_id AND m.deleted_at IS NULL
			GROUP BY mcm.category_id
		) cnt ON cnt.category_id = mc.id
		WHERE mc.id = ?
	`, id).Scan(&item)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || item.ID == uuid.Nil {
		return nil, gorm.ErrRecordNotFound
	}
	var sugs []CuisineSuggestionInput
	if err := r.db.WithContext(ctx).Raw(`
		SELECT category_name, COALESCE(category_name_bn, '') AS category_name_bn, sort_order
		FROM cuisine_category_suggestions
		WHERE cuisine_id = ?
		ORDER BY sort_order ASC, category_name ASC
	`, id).Scan(&sugs).Error; err == nil && len(sugs) > 0 {
		item.SuggestedCategories = sugs
	}
	return &item, nil
}

func (r *adminRepo) saveCuisineSuggestions(ctx context.Context, cuisineID uuid.UUID, sugs []CuisineSuggestionInput) {
	_ = r.db.WithContext(ctx).Exec("DELETE FROM cuisine_category_suggestions WHERE cuisine_id = ?", cuisineID).Error
	for idx, s := range sugs {
		name := strings.TrimSpace(s.CategoryName)
		if name == "" {
			continue
		}
		order := s.SortOrder
		if order == 0 {
			order = idx + 1
		}
		_ = r.db.WithContext(ctx).Exec(`
			INSERT INTO cuisine_category_suggestions (cuisine_id, category_name, category_name_bn, sort_order)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (cuisine_id, category_name) DO UPDATE SET
				category_name_bn = EXCLUDED.category_name_bn,
				sort_order = EXCLUDED.sort_order
		`, cuisineID, name, nullIfEmptyString(s.CategoryNameBn), order).Error
	}
}

func (r *adminRepo) CreateGlobalCategory(ctx context.Context, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	reqTaxType := strings.ToLower(strings.TrimSpace(req.TaxonomyType))
	if reqTaxType == "cuisine" && !catalogcfg.IsNestedCuisinesEnabled(ctx, r.db) {
		req.ParentID = nil
	}
	slugBase := strings.TrimSpace(req.Slug)
	var slug string
	if slugBase != "" {
		candidate := slugifyAdmin(slugBase)
		var dup int64
		_ = r.db.WithContext(ctx).Table("merchant_categories").Where("slug = ?", candidate).Count(&dup).Error
		if dup > 0 {
			return nil, newAdminUserErr(http.StatusConflict, "slug_conflict", fmt.Sprintf("Slug %q is already in use", candidate))
		}
		slug = candidate
	} else {
		slug = r.ensureUniqueSlug(ctx, "merchant_categories", req.Name, nil)
	}
	vertical, err := r.resolveCategoryVertical(ctx, uuid.Nil, req.ParentID, req.Vertical)
	if err != nil {
		return nil, err
	}
	allowSubs := true
	if req.AllowMerchantSubcategories != nil {
		allowSubs = *req.AllowMerchantSubcategories
	}
	lockedByAdmin := true
	if req.IsLockedByAdmin != nil {
		lockedByAdmin = *req.IsLockedByAdmin
	}
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	nameBn := localize.ResolveBnField(name, req.NameBn, "", false)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, "", false)
	translations := localize.MergeTranslation(nil, map[string]string{
		"name":        name,
		"description": desc,
	}, req.Translations)

	taxType := strings.ToLower(strings.TrimSpace(req.TaxonomyType))
	if taxType != "cuisine" {
		taxType = "category"
	}
	if taxType == "cuisine" {
		vertical = "food"
	}

	serviceIDs, primaryServiceID := normalizeServiceIDs(req.ServiceIDs, req.ServiceID)
	metaKeywordsJSON := marshalCategoryStringSliceJSON(req.MetaKeywords)
	filterAttrsJSON := marshalCategoryStringSliceJSON(req.FilterAttributes)
	serviceIDsJSON := marshalUUIDSliceJSON(serviceIDs)

	cat := &models.MerchantCategory{
		ID:                         uuid.New(),
		Name:                       name,
		NameBn:                     nullIfEmptyString(nameBn),
		Slug:                       slug,
		ParentID:                   req.ParentID,
		IconURL:                    nullIfEmptyString(req.IconURL),
		CoverURL:                   nullIfEmptyString(req.CoverURL),
		Description:                nullIfEmptyString(desc),
		DescriptionBn:              nullIfEmptyString(descBn),
		ColorHex:                   nullIfEmptyString(req.ColorHex),
		SortOrder:                  req.SortOrder,
		IsActive:                   req.IsActive,
		IsFeatured:                 req.IsFeatured,
		Vertical:                   vertical,
		TaxonomyType:               taxType,
		VerticalID:                 req.VerticalID,
		ServiceID:                  primaryServiceID,
		CountryID:                  normalizeScopeCountryID(req.Scope, req.CountryID, nil),
		AllowMerchantSubcategories: allowSubs,
		IsLockedByAdmin:            lockedByAdmin,
		MetaTitle:                  nullIfEmptyString(strings.TrimSpace(req.MetaTitle)),
		MetaDescription:            nullIfEmptyString(strings.TrimSpace(req.MetaDescription)),
		FilterAttributes:           models.JSON(filterAttrsJSON),
		Translations:               models.JSON(translations),
	}
	if err := r.db.WithContext(ctx).Create(cat).Error; err != nil {
		return nil, err
	}
	_ = r.db.WithContext(ctx).Exec(`
		UPDATE merchant_categories
		SET service_ids = ARRAY(SELECT jsonb_array_elements_text(?::jsonb)::uuid),
		    meta_keywords = ARRAY(SELECT jsonb_array_elements_text(?::jsonb))
		WHERE id = ?
	`, serviceIDsJSON, metaKeywordsJSON, cat.ID).Error
	if len(req.SuggestedCategories) > 0 {
		r.saveCuisineSuggestions(ctx, cat.ID, req.SuggestedCategories)
	}
	return r.GetGlobalCategoryByID(ctx, cat.ID)
}

func normalizeServiceIDs(ids []uuid.UUID, fallback *uuid.UUID) ([]uuid.UUID, *uuid.UUID) {
	seen := make(map[uuid.UUID]struct{}, len(ids)+1)
	out := make([]uuid.UUID, 0, len(ids)+1)
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) == 0 && fallback != nil && *fallback != uuid.Nil {
		out = append(out, *fallback)
	}
	var primary *uuid.UUID
	if len(out) > 0 {
		first := out[0]
		primary = &first
	}
	return out, primary
}

func marshalCategoryStringSliceJSON(items []string) string {
	cleaned := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, s := range items {
		v := strings.TrimSpace(s)
		if v == "" {
			continue
		}
		k := strings.ToLower(v)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		cleaned = append(cleaned, v)
	}
	b, err := json.Marshal(cleaned)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func marshalUUIDSliceJSON(ids []uuid.UUID) string {
	strs := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != uuid.Nil {
			strs = append(strs, id.String())
		}
	}
	b, err := json.Marshal(strs)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func (r *adminRepo) UpdateGlobalCategory(ctx context.Context, id uuid.UUID, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	var existing models.MerchantCategory
	if err := r.db.WithContext(ctx).First(&existing, "id = ?", id).Error; err != nil {
		return nil, err
	}
	effTaxType := strings.ToLower(strings.TrimSpace(req.TaxonomyType))
	if effTaxType == "" {
		effTaxType = strings.ToLower(strings.TrimSpace(existing.TaxonomyType))
	}
	if effTaxType == "cuisine" && !catalogcfg.IsNestedCuisinesEnabled(ctx, r.db) {
		req.ParentID = existing.ParentID
	}
	slug := existing.Slug
	if strings.TrimSpace(req.Slug) != "" {
		candidate := slugifyAdmin(req.Slug)
		if candidate != existing.Slug {
			var dup int64
			_ = r.db.WithContext(ctx).Table("merchant_categories").Where("slug = ? AND id != ?", candidate, id).Count(&dup).Error
			if dup > 0 {
				return nil, newAdminUserErr(http.StatusConflict, "slug_conflict", fmt.Sprintf("Slug %q is already in use", candidate))
			}
			slug = candidate
		}
	}
	vertical, err := r.resolveCategoryVertical(ctx, id, req.ParentID, firstNonEmptyStr(req.Vertical, existing.Vertical))
	if err != nil {
		return nil, err
	}
	curNameBn := ""
	if existing.NameBn != nil {
		curNameBn = *existing.NameBn
	}
	curDescBn := ""
	if existing.DescriptionBn != nil {
		curDescBn = *existing.DescriptionBn
	}
	name := strings.TrimSpace(req.Name)
	desc := strings.TrimSpace(req.Description)
	nameBn := localize.ResolveBnField(name, req.NameBn, curNameBn, true)
	descBn := localize.ResolveBnField(desc, req.DescriptionBn, curDescBn, true)
	translations := localize.MergeTranslation([]byte(existing.Translations), map[string]string{
		"name":        name,
		"description": desc,
	}, req.Translations)

	serviceIDs, primaryServiceID := normalizeServiceIDs(req.ServiceIDs, req.ServiceID)
	serviceIDsJSON := marshalUUIDSliceJSON(serviceIDs)
	metaKeywordsJSON := marshalCategoryStringSliceJSON(req.MetaKeywords)
	filterAttrsJSON := marshalCategoryStringSliceJSON(req.FilterAttributes)

	updates := map[string]interface{}{
		"name":              name,
		"name_bn":           nullIfEmptyString(nameBn),
		"slug":              slug,
		"vertical":          vertical,
		"vertical_id":       req.VerticalID,
		"service_id":        primaryServiceID,
		"service_ids":       gorm.Expr("ARRAY(SELECT jsonb_array_elements_text(?::jsonb)::uuid)", serviceIDsJSON),
		"parent_id":         req.ParentID,
		"icon_url":          nullIfEmptyString(req.IconURL),
		"cover_url":         nullIfEmptyString(req.CoverURL),
		"description":       nullIfEmptyString(desc),
		"description_bn":    nullIfEmptyString(descBn),
		"color_hex":         nullIfEmptyString(req.ColorHex),
		"sort_order":        req.SortOrder,
		"is_active":         req.IsActive,
		"is_featured":       req.IsFeatured,
		"country_id":        normalizeScopeCountryID(req.Scope, req.CountryID, existing.CountryID),
		"meta_title":        nullIfEmptyString(strings.TrimSpace(req.MetaTitle)),
		"meta_description":  nullIfEmptyString(strings.TrimSpace(req.MetaDescription)),
		"meta_keywords":     gorm.Expr("ARRAY(SELECT jsonb_array_elements_text(?::jsonb))", metaKeywordsJSON),
		"filter_attributes": gorm.Expr("?::jsonb", filterAttrsJSON),
		"translations":      gorm.Expr("?::jsonb", string(translations)),
	}
	if tt := strings.ToLower(strings.TrimSpace(req.TaxonomyType)); tt == "category" || tt == "cuisine" {
		updates["taxonomy_type"] = tt
		if tt == "cuisine" {
			updates["vertical"] = "food"
			vertical = "food"
		}
	}
	if req.AllowMerchantSubcategories != nil {
		updates["allow_merchant_subcategories"] = *req.AllowMerchantSubcategories
	}
	if req.IsLockedByAdmin != nil {
		updates["is_locked_by_admin"] = *req.IsLockedByAdmin
	}
	if err := r.db.WithContext(ctx).Model(&models.MerchantCategory{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	r.cascadeCategoryVertical(ctx, id, vertical)
	if req.SuggestedCategories != nil {
		r.saveCuisineSuggestions(ctx, id, req.SuggestedCategories)
	}
	return r.GetGlobalCategoryByID(ctx, id)
}

func (r *adminRepo) ToggleGlobalCategoryFeatured(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error) {
	res := r.db.WithContext(ctx).
		Exec("UPDATE merchant_categories SET is_featured = NOT COALESCE(is_featured, false) WHERE id = ?", id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.GetGlobalCategoryByID(ctx, id)
}

func (r *adminRepo) ReorderGlobalCategories(ctx context.Context, items []AdminCuisineReorderItem) error {
	nestedEnabled := catalogcfg.IsNestedCuisinesEnabled(ctx, r.db)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			if it.SetParent && nestedEnabled {
				vertical, err := (&adminRepo{db: tx}).resolveCategoryVertical(ctx, it.ID, it.ParentID, "")
				if err != nil {
					return err
				}
				if err := tx.Exec("UPDATE merchant_categories SET parent_id = ?, vertical = ? WHERE id = ?", it.ParentID, vertical, it.ID).Error; err != nil {
					return err
				}
			}
			if err := tx.Exec("UPDATE merchant_categories SET sort_order = ? WHERE id = ?", it.SortOrder, it.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *adminRepo) ToggleGlobalCategoryStatus(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error) {
	res := r.db.WithContext(ctx).
		Exec("UPDATE merchant_categories SET is_active = NOT COALESCE(is_active, true) WHERE id = ?", id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.GetGlobalCategoryByID(ctx, id)
}

func (r *adminRepo) DeleteGlobalCategory(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE commission_rules SET category_id = NULL WHERE category_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE merchant_categories SET parent_id = (SELECT parent_id FROM merchant_categories WHERE id = ?) WHERE parent_id = ?", id, id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM merchant_category_map WHERE category_id = ?", id).Error; err != nil {
			return err
		}
		res := tx.Exec("DELETE FROM merchant_categories WHERE id = ?", id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

// ── Admin Stores CRUD (enriched AdminStoreItem) ─────────────────────────────

type adminStoreScanRow struct {
	ID                uuid.UUID  `gorm:"column:id"`
	UserID            uuid.UUID  `gorm:"column:user_id"`
	BusinessName      string     `gorm:"column:business_name"`
	Slug              string     `gorm:"column:slug"`
	BusinessType      *string    `gorm:"column:business_type"`
	Description       *string    `gorm:"column:description"`
	LogoURL           *string    `gorm:"column:logo_url"`
	CoverImageURL     *string    `gorm:"column:cover_image_url"`
	Phone             *string    `gorm:"column:phone"`
	Email             *string    `gorm:"column:email"`
	OwnerName         *string    `gorm:"column:owner_name"`
	OwnerRole         *string    `gorm:"column:owner_role"`
	OwnerPhone        *string    `gorm:"column:owner_phone"`
	OwnerEmail        *string    `gorm:"column:owner_email"`
	TaxID             *string    `gorm:"column:tax_id"`
	VATRateOverride   *float64   `gorm:"column:vat_rate_override"`
	FullAddress       *string    `gorm:"column:full_address"`
	Postcode          *string    `gorm:"column:postcode"`
	Latitude          *float64   `gorm:"column:latitude"`
	Longitude         *float64   `gorm:"column:longitude"`
	CityID               *uuid.UUID       `gorm:"column:city_id"`
	ZoneID               *uuid.UUID       `gorm:"column:zone_id"`
	CountryID            *uuid.UUID       `gorm:"column:country_id"`
	Currency             string           `gorm:"column:currency"`
	CommissionRate       float64          `gorm:"column:commission_rate"`
	FreeDeliveryRadius   float64          `gorm:"column:free_delivery_radius"`
	FreeDeliveryMinOrder int64            `gorm:"column:free_delivery_min_order"`
	ExtraPerMileCharge   int64            `gorm:"column:extra_per_mile_charge"`
	MaxDeliveryRadius    *float64         `gorm:"column:max_delivery_radius"`
	BankAccount          models.JSON      `gorm:"column:bank_account"`
	IsVerified          bool       `gorm:"column:is_verified"`
	PendingDocsFollowup bool       `gorm:"column:pending_docs_followup"`
	IsFeatured        bool       `gorm:"column:is_featured"`
	IsBusy            bool       `gorm:"column:is_busy"`
	Status            string     `gorm:"column:status"`
	RatingAvg         float64    `gorm:"column:rating_avg"`
	RatingCount       int        `gorm:"column:rating_count"`
	PrepTimeAvg       *int       `gorm:"column:prep_time_avg"`
	DrugLicenseNumber *string    `gorm:"column:drug_license_number"`
	AutoAcceptOrders  bool             `gorm:"column:auto_accept_orders"`
	KDSEnabled        bool             `gorm:"column:kds_enabled"`
	BusinessModels    models.StringArr `gorm:"column:business_models"`
	Landmark          *string          `gorm:"column:landmark"`
	CODEnabled        bool             `gorm:"column:cod_enabled"`
	CODStatus         string           `gorm:"column:cod_status"`
	MetaTitle         *string          `gorm:"column:meta_title"`
	MetaDescription   *string          `gorm:"column:meta_description"`
	MetaKeywords      models.StringArr `gorm:"column:meta_keywords"`
	CreatedAt         time.Time        `gorm:"column:created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at"`
	ZoneName          string     `gorm:"column:zone_name"`
	CityName          string     `gorm:"column:city_name"`
	CategoryCount     int64      `gorm:"column:category_count"`
	ProductCount      int64      `gorm:"column:product_count"`
	OrderCount        int64      `gorm:"column:order_count"`
	AcceptanceRate    float64    `gorm:"column:acceptance_rate"`
	CancellationRate  float64    `gorm:"column:cancellation_rate"`
	CompletedOrders   int64      `gorm:"column:completed_orders"`
}

func (r *adminRepo) buildAdminStoreItems(ctx context.Context, rows []adminStoreScanRow) []AdminStoreItem {
	items := make([]AdminStoreItem, 0, len(rows))
	if len(rows) == 0 {
		return items
	}

	merchantIDs := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		merchantIDs[i] = row.ID
	}

	type catMapRow struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		CategoryID uuid.UUID `gorm:"column:category_id"`
	}
	var catMaps []catMapRow
	_ = r.db.WithContext(ctx).Table("merchant_category_map").
		Select("merchant_id, category_id").
		Where("merchant_id IN ?", merchantIDs).
		Scan(&catMaps).Error

	globalCatByMerchant := make(map[uuid.UUID][]string, len(rows))
	for _, cm := range catMaps {
		globalCatByMerchant[cm.MerchantID] = append(globalCatByMerchant[cm.MerchantID], cm.CategoryID.String())
	}

	type svcZoneRow struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		ZoneID     uuid.UUID `gorm:"column:zone_id"`
	}
	var svcZones []svcZoneRow
	_ = r.db.WithContext(ctx).Table("merchant_service_zones").
		Select("merchant_id, zone_id").
		Where("merchant_id IN ?", merchantIDs).
		Scan(&svcZones).Error
	serviceZonesByMerchant := make(map[uuid.UUID][]string, len(rows))
	for _, sz := range svcZones {
		serviceZonesByMerchant[sz.MerchantID] = append(serviceZonesByMerchant[sz.MerchantID], sz.ZoneID.String())
	}

	type svcRow struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		Slug       string    `gorm:"column:slug"`
		IsPrimary  bool      `gorm:"column:is_primary"`
	}
	var svcRows []svcRow
	_ = r.db.WithContext(ctx).Table("merchant_services ms").
		Select("ms.merchant_id, s.slug, COALESCE(ms.is_primary, false) AS is_primary").
		Joins("JOIN services s ON s.id = ms.service_id").
		Where("ms.merchant_id IN ?", merchantIDs).
		Scan(&svcRows).Error

	servicesByMerchant := make(map[uuid.UUID][]string, len(rows))
	primaryServicesByMerchant := make(map[uuid.UUID][]string, len(rows))
	for _, sv := range svcRows {
		servicesByMerchant[sv.MerchantID] = append(servicesByMerchant[sv.MerchantID], sv.Slug)
		if sv.IsPrimary {
			primaryServicesByMerchant[sv.MerchantID] = append(primaryServicesByMerchant[sv.MerchantID], sv.Slug)
		}
	}

	type capRow struct {
		MerchantID      uuid.UUID `gorm:"column:merchant_id"`
		BusinessType    string    `gorm:"column:business_type"`
		ConfigDineIn    *bool     `gorm:"column:config_dine_in"`
		ConfigDelivery  *bool     `gorm:"column:config_delivery"`
		ConfigPickup    *bool      `gorm:"column:config_pickup"`
		BookingEnabled  *bool      `gorm:"column:booking_enabled"`
		OverrideEnabled *bool      `gorm:"column:override_enabled"`
		BTFlagEnabled   *bool      `gorm:"column:bt_flag_enabled"`
		BrandID         *uuid.UUID `gorm:"column:brand_id"`
		BrandName       *string    `gorm:"column:brand_name"`
	}
	var capRows []capRow
	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			m.id AS merchant_id,
			COALESCE(m.business_type, '') AS business_type,
			CASE WHEN m.config ? 'dine_in_enabled' AND jsonb_typeof(m.config->'dine_in_enabled') = 'boolean'
				THEN (m.config->>'dine_in_enabled')::boolean ELSE NULL END AS config_dine_in,
			CASE WHEN m.config ? 'delivery_enabled' AND jsonb_typeof(m.config->'delivery_enabled') = 'boolean'
				THEN (m.config->>'delivery_enabled')::boolean ELSE NULL END AS config_delivery,
			CASE WHEN m.config ? 'pickup_enabled' AND jsonb_typeof(m.config->'pickup_enabled') = 'boolean'
				THEN (m.config->>'pickup_enabled')::boolean ELSE NULL END AS config_pickup,
			mbs.enabled AS booking_enabled,
			mfo.enabled AS override_enabled,
			btff.enabled AS bt_flag_enabled,
			m.brand_id AS brand_id,
			b.name AS brand_name
		FROM merchants m
		LEFT JOIN brands b ON b.id = m.brand_id
		LEFT JOIN merchant_booking_settings mbs ON mbs.merchant_id = m.id
		LEFT JOIN merchant_feature_overrides mfo ON mfo.merchant_id = m.id AND mfo.feature_key = 'dine_in'
		LEFT JOIN business_type_feature_flags btff ON btff.business_type = m.business_type AND btff.feature_key = 'dine_in'
		WHERE m.id IN ?`, merchantIDs).Scan(&capRows).Error
	capByMerchant := make(map[uuid.UUID]capRow, len(capRows))
	for _, cr := range capRows {
		capByMerchant[cr.MerchantID] = cr
	}

	for _, row := range rows {
		var zoneObj *AdminStoreZone
		if row.ZoneID != nil && *row.ZoneID != uuid.Nil && row.ZoneName != "" {
			zoneObj = &AdminStoreZone{
				ID:   *row.ZoneID,
				Name: row.ZoneName,
			}
		}
		gCats := globalCatByMerchant[row.ID]
		if gCats == nil {
			gCats = []string{}
		}
		svcSlugs := servicesByMerchant[row.ID]
		if svcSlugs == nil {
			svcSlugs = []string{}
		}
		primarySlugs := primaryServicesByMerchant[row.ID]
		if row.BusinessType != nil && *row.BusinessType != "" {
			found := false
			for _, s := range svcSlugs {
				if s == *row.BusinessType {
					found = true
					break
				}
			}
			if !found {
				svcSlugs = append([]string{*row.BusinessType}, svcSlugs...)
			}
			if len(primarySlugs) == 0 {
				primarySlugs = []string{*row.BusinessType}
			}
		}
		if primarySlugs == nil {
			primarySlugs = []string{}
		}
		bm := []string(row.BusinessModels)
		if len(bm) == 0 {
			bm = []string{"B2C"}
		}
		codSt := row.CODStatus
		if codSt == "" {
			codSt = "disabled"
		}
		var bankAccount models.JSON
		if len(row.BankAccount) > 0 && string(row.BankAccount) != "null" {
			bankAccount = row.BankAccount
		}
		items = append(items, AdminStoreItem{
			ID:                   row.ID,
			UserID:               row.UserID,
			BusinessName:         row.BusinessName,
			Slug:                 row.Slug,
			BusinessType:         row.BusinessType,
			Description:          row.Description,
			LogoURL:              row.LogoURL,
			CoverImageURL:        row.CoverImageURL,
			Phone:                row.Phone,
			Email:                row.Email,
			OwnerName:            row.OwnerName,
			OwnerRole:            row.OwnerRole,
			OwnerPhone:           row.OwnerPhone,
			OwnerEmail:           row.OwnerEmail,
			TaxID:                row.TaxID,
			VATRateOverride:      row.VATRateOverride,
			FullAddress:          row.FullAddress,
			Postcode:             row.Postcode,
			Latitude:             row.Latitude,
			Longitude:            row.Longitude,
			CityID:               row.CityID,
			ZoneID:               row.ZoneID,
			CountryID:            row.CountryID,
			CommissionRate:       row.CommissionRate,
			FreeDeliveryRadius:   row.FreeDeliveryRadius,
			FreeDeliveryMinOrder: row.FreeDeliveryMinOrder,
			ExtraPerMileCharge:   row.ExtraPerMileCharge,
			MaxDeliveryRadius:    row.MaxDeliveryRadius,
			BankAccount:          bankAccount,
			IsVerified:          row.IsVerified,
			PendingDocsFollowup: row.PendingDocsFollowup,
			IsFeatured:        row.IsFeatured,
			IsBusy:            row.IsBusy,
			Status:            row.Status,
			Currency:          row.Currency,
			RatingAvg:         row.RatingAvg,
			RatingCount:       row.RatingCount,
			PrepTimeAvg:       row.PrepTimeAvg,
			AutoAcceptOrders:  row.AutoAcceptOrders,
			KDSEnabled:        row.KDSEnabled,
			CreatedAt:         row.CreatedAt,
			UpdatedAt:         row.UpdatedAt,
			Zone:              zoneObj,
			ZoneName:          row.ZoneName,
			CityName:          row.CityName,
			CategoryCount:     row.CategoryCount,
			ProductCount:      row.ProductCount,
			OrderCount:        row.OrderCount,
			AcceptanceRate:    row.AcceptanceRate,
			CancellationRate:  row.CancellationRate,
			CompletedOrders:   row.CompletedOrders,
			GlobalCategoryIDs: gCats,
			ServiceZoneIDs: func() []string {
				if list := serviceZonesByMerchant[row.ID]; len(list) > 0 {
					return list
				}
				return []string{}
			}(),
			ServiceSlugs:      svcSlugs,
			PrimaryServiceIDs: primarySlugs,
			DrugLicenseNumber: row.DrugLicenseNumber,
			BusinessModels:    bm,
			Landmark:          row.Landmark,
			CODEnabled:        row.CODEnabled,
			CODStatus:         codSt,
			MetaTitle:         row.MetaTitle,
			MetaDescription:   row.MetaDescription,
			MetaKeywords: func() []string {
				if len(row.MetaKeywords) == 0 {
					return []string{}
				}
				return []string(row.MetaKeywords)
			}(),
			DineInEnabled: func() bool {
				cr := capByMerchant[row.ID]
				bt := cr.BusinessType
				if bt == "" && row.BusinessType != nil {
					bt = *row.BusinessType
				}
				return tablebooking.EvaluateMerchantDineInState(tablebooking.DineInStateInput{
					BusinessType:            bt,
					ServiceSlugs:            svcSlugs,
					ConfigDineInEnabled:     cr.ConfigDineIn,
					BookingSettingsEnabled:  cr.BookingEnabled,
					FeatureOverrideEnabled:  cr.OverrideEnabled,
					BusinessTypeFlagEnabled: cr.BTFlagEnabled,
				}).Enabled
			}(),
			DeliveryEnabled: func() bool {
				if cr, ok := capByMerchant[row.ID]; ok && cr.ConfigDelivery != nil {
					return *cr.ConfigDelivery
				}
				return true
			}(),
			PickupEnabled: func() bool {
				if cr, ok := capByMerchant[row.ID]; ok && cr.ConfigPickup != nil {
					return *cr.ConfigPickup
				}
				return true
			}(),
			BrandID:   capByMerchant[row.ID].BrandID,
			BrandName: capByMerchant[row.ID].BrandName,
		})
	}
	return items
}

// resolveServiceIDsBySlug looks up services.id for each requested slug, skipping any slug that
// doesn't match a known service (defensive against a stale frontend option list) rather than
// failing the whole save.
func (r *adminRepo) resolveServiceIDsBySlug(ctx context.Context, tx *gorm.DB, slugs []string) (map[string]uuid.UUID, error) {
	out := make(map[string]uuid.UUID, len(slugs))
	clean := make([]string, 0, len(slugs))
	for _, s := range slugs {
		s = strings.TrimSpace(s)
		if s != "" {
			clean = append(clean, s)
		}
	}
	if len(clean) == 0 {
		return out, nil
	}
	type row struct {
		ID   uuid.UUID `gorm:"column:id"`
		Slug string    `gorm:"column:slug"`
	}
	var rows []row
	if err := tx.WithContext(ctx).Table("services").Select("id, slug").Where("slug IN ?", clean).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, rw := range rows {
		out[rw.Slug] = rw.ID
	}
	return out, nil
}

// syncMerchantServices replaces merchantID's merchant_services rows with the given slugs,
// marking every slug in primarySlugs (or primarySlug fallback) as is_primary = true.
// Unknown slugs are silently skipped (see resolveServiceIDsBySlug).
func (r *adminRepo) syncMerchantServices(ctx context.Context, tx *gorm.DB, merchantID uuid.UUID, slugs []string, primarySlug string, primarySlugs []string, replace bool) error {
	if replace {
		if err := tx.WithContext(ctx).Exec("DELETE FROM merchant_services WHERE merchant_id = ?", merchantID).Error; err != nil {
			return err
		}
	}
	idBySlug, err := r.resolveServiceIDsBySlug(ctx, tx, slugs)
	if err != nil {
		return err
	}
	primarySet := make(map[string]bool, len(primarySlugs)+1)
	for _, ps := range primarySlugs {
		if clean := strings.TrimSpace(ps); clean != "" {
			primarySet[clean] = true
		}
	}
	if len(primarySet) == 0 && strings.TrimSpace(primarySlug) != "" {
		primarySet[strings.TrimSpace(primarySlug)] = true
	}
	for _, slug := range slugs {
		cleanSlug := strings.TrimSpace(slug)
		svcID, ok := idBySlug[cleanSlug]
		if !ok {
			continue
		}
		isPrimary := primarySet[cleanSlug]
		if err := tx.WithContext(ctx).Exec(`
			INSERT INTO merchant_services (merchant_id, service_id, is_primary)
			VALUES (?, ?, ?)
			ON CONFLICT (merchant_id, service_id) DO UPDATE SET is_primary = EXCLUDED.is_primary
		`, merchantID, svcID, isPrimary).Error; err != nil {
			return err
		}
	}
	return nil
}

const adminStoreSelectSQL = `
	SELECT
		m.id,
		m.user_id,
		m.business_name,
		m.slug,
		m.business_type,
		m.description,
		m.logo_url,
		m.cover_image_url,
		m.phone,
		m.email,
		m.owner_name,
		ou.role AS owner_role,
		ou.phone AS owner_phone,
		ou.email AS owner_email,
		m.tax_id,
		m.vat_rate_override,
		m.full_address,
		m.postcode,
		ST_Y(m.location::geometry) AS latitude,
		ST_X(m.location::geometry) AS longitude,
		m.city_id,
		m.zone_id,
		m.country_id,
		UPPER(COALESCE(NULLIF(TRIM(m.currency), ''), 'BDT')) AS currency,
		COALESCE(m.commission_rate, 20.00) AS commission_rate,
		COALESCE(m.free_delivery_radius, 0) AS free_delivery_radius,
		COALESCE(m.free_delivery_min_order, 0) AS free_delivery_min_order,
		COALESCE(m.extra_per_mile_charge, 0) AS extra_per_mile_charge,
		m.max_delivery_radius,
		m.bank_account,
		COALESCE(m.is_verified, false) AS is_verified,
		COALESCE(m.pending_docs_followup, false) AS pending_docs_followup,
		COALESCE(m.is_featured, false) AS is_featured,
		COALESCE(m.is_busy, false) AS is_busy,
		COALESCE(m.status, 'pending') AS status,
		COALESCE(m.rating_avg, 0) AS rating_avg,
		COALESCE(m.rating_count, 0) AS rating_count,
		m.prep_time_avg,
		m.drug_license_number,
		COALESCE(m.auto_accept_orders, false) AS auto_accept_orders,
		COALESCE(m.kds_enabled, false) AS kds_enabled,
		COALESCE(m.business_models, ARRAY['B2C']::text[]) AS business_models,
		m.landmark,
		COALESCE(m.cod_enabled, false) AS cod_enabled,
		COALESCE(m.cod_status, 'disabled') AS cod_status,
		m.meta_title,
		m.meta_description,
		COALESCE(m.meta_keywords, '{}'::text[]) AS meta_keywords,
		m.created_at,
		m.updated_at,
		COALESCE(z.name, '') AS zone_name,
		COALESCE(NULLIF(m.city_name, ''), c.name, '') AS city_name,
		COALESCE(pc.cnt, 0) AS category_count,
		COALESCE(pr.cnt, 0) AS product_count,
		COALESCE(od.cnt, 0) AS order_count,
		COALESCE(sla.acceptance_rate, 100.0) AS acceptance_rate,
		COALESCE(sla.cancellation_rate, 0.0) AS cancellation_rate,
		COALESCE(sla.completed_orders, 0) AS completed_orders
	FROM merchants m
	LEFT JOIN users ou ON ou.id = m.user_id AND ou.deleted_at IS NULL
	LEFT JOIN zones z ON z.id = m.zone_id
	LEFT JOIN cities c ON c.id = m.city_id
	LEFT JOIN (
		SELECT merchant_id, COUNT(*) AS cnt
		FROM product_categories
		GROUP BY merchant_id
	) pc ON pc.merchant_id = m.id
	LEFT JOIN (
		SELECT merchant_id, COUNT(*) AS cnt
		FROM products
		WHERE deleted_at IS NULL
		GROUP BY merchant_id
	) pr ON pr.merchant_id = m.id
	LEFT JOIN (
		SELECT merchant_id, COUNT(*) AS cnt
		FROM orders
		WHERE merchant_id IS NOT NULL
		GROUP BY merchant_id
	) od ON od.merchant_id = m.id
	LEFT JOIN (
		SELECT
			merchant_id,
			COUNT(*) FILTER (WHERE status = 'delivered') AS completed_orders,
			COALESCE(ROUND(100.0 * COUNT(*) FILTER (WHERE status NOT IN ('cancelled', 'rejected')) / NULLIF(COUNT(*), 0), 1), 100.0) AS acceptance_rate,
			COALESCE(ROUND(100.0 * COUNT(*) FILTER (WHERE status IN ('cancelled', 'rejected')) / NULLIF(COUNT(*), 0), 1), 0.0) AS cancellation_rate
		FROM orders
		WHERE merchant_id IS NOT NULL
		  AND created_at >= now() - interval '30 days'
		GROUP BY merchant_id
	) sla ON sla.merchant_id = m.id
	WHERE m.deleted_at IS NULL
`

func (r *adminRepo) GetStores(ctx context.Context) ([]AdminStoreItem, error) {
	var rows []adminStoreScanRow
	err := r.db.WithContext(ctx).Raw(adminStoreSelectSQL + `
		ORDER BY m.is_featured DESC, m.rating_avg DESC, m.business_name ASC
	`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return r.buildAdminStoreItems(ctx, rows), nil
}

func (r *adminRepo) GetStoreByID(ctx context.Context, id uuid.UUID) (*AdminStoreItem, error) {
	var rows []adminStoreScanRow
	err := r.db.WithContext(ctx).Raw(adminStoreSelectSQL+`
		AND m.id = ?
	`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	items := r.buildAdminStoreItems(ctx, rows)
	return &items[0], nil
}

func (r *adminRepo) resolveZoneCityAndPoint(ctx context.Context, zoneID *uuid.UUID, countryID ...*uuid.UUID) (cityID *uuid.UUID, lng, lat float64) {
	if defLat, defLng, ok := middleware.GetDefaultCoordsFromContext(ctx); ok {
		lat, lng = defLat, defLng
	}
	var resolvedCountryID *uuid.UUID
	if len(countryID) > 0 && countryID[0] != nil && *countryID[0] != uuid.Nil {
		resolvedCountryID = countryID[0]
	}
	if zoneID != nil && *zoneID != uuid.Nil {
		type zoneGeoRow struct {
			CityID    *uuid.UUID `gorm:"column:city_id"`
			CountryID *uuid.UUID `gorm:"column:country_id"`
			Lng       float64    `gorm:"column:lng"`
			Lat       float64    `gorm:"column:lat"`
		}
		var zg zoneGeoRow
		res := r.db.WithContext(ctx).Raw(`
			SELECT
				z.city_id,
				z.country_id,
				COALESCE(ST_X(ST_Centroid(z.boundary::geometry)), z.center_lng, c.default_lng, 0) AS lng,
				COALESCE(ST_Y(ST_Centroid(z.boundary::geometry)), z.center_lat, c.default_lat, 0) AS lat
			FROM zones z
			LEFT JOIN countries c ON c.id = z.country_id
			WHERE z.id = ?
		`, *zoneID).Scan(&zg)
		if res.Error == nil && res.RowsAffected > 0 {
			cityID = zg.CityID
			if resolvedCountryID == nil && zg.CountryID != nil && *zg.CountryID != uuid.Nil {
				resolvedCountryID = zg.CountryID
			}
			if zg.Lng != 0 || zg.Lat != 0 {
				lng, lat = zg.Lng, zg.Lat
			}
		}
	}
	if cityID == nil {
		var defaultCityID uuid.UUID
		if resolvedCountryID != nil {
			res := r.db.WithContext(ctx).Raw(`
				SELECT id FROM cities
				WHERE country_id = ?
				ORDER BY is_active DESC, created_at ASC
				LIMIT 1
			`, *resolvedCountryID).Scan(&defaultCityID)
			if res.Error == nil && defaultCityID != uuid.Nil {
				cityID = &defaultCityID
			}
		}
		if cityID == nil {
			res2 := r.db.WithContext(ctx).Raw(`SELECT id FROM cities ORDER BY is_active DESC, created_at ASC LIMIT 1`).Scan(&defaultCityID)
			if res2.Error == nil && defaultCityID != uuid.Nil {
				cityID = &defaultCityID
			}
		}
	}
	return cityID, lng, lat
}

func (r *adminRepo) CreateStore(ctx context.Context, ownerID uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error) {
	if err := validateStoreBusinessType(ctx, r.db, req.BusinessType); err != nil {
		return nil, err
	}
	businessType := strings.ToLower(strings.TrimSpace(req.BusinessType))

	newID := uuid.New()
	slugSource := strings.TrimSpace(req.Slug)
	if slugSource == "" {
		slugSource = req.BusinessName
	}
	slug := r.ensureUniqueSlug(ctx, "merchants", slugSource, nil)
	storeMetaKeywords := models.StringArr(normalizeSEOKeywords(req.MetaKeywords))

	bizModels, err := sanitizeBusinessModels(req.BusinessModels)
	if err != nil {
		return nil, err
	}
	codEnabled, codStatus, _, err := resolveAdminCODFields(req.CODEnabled, req.CODStatus)
	if err != nil {
		return nil, err
	}

	// Resolve country_id: explicit req.CountryID -> zone's country_id -> active GeoContext.CountryID
	var countryID *uuid.UUID
	if req.CountryID != nil && *req.CountryID != uuid.Nil {
		cid := *req.CountryID
		countryID = &cid
	}
	zoneID := req.ZoneID
	if countryID == nil && zoneID != nil && *zoneID != uuid.Nil {
		var zcid uuid.UUID
		if err := r.db.WithContext(ctx).Raw(`SELECT country_id FROM zones WHERE id = ?`, *zoneID).Scan(&zcid).Error; err == nil && zcid != uuid.Nil {
			countryID = &zcid
		}
	}
	if countryID == nil {
		if gc := middleware.GetGeoContextFromContext(ctx); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
			cid := gc.CountryID
			countryID = &cid
		}
	}

	hasExplicitCoords := req.Latitude != nil && req.Longitude != nil &&
		!math.IsNaN(*req.Latitude) && !math.IsNaN(*req.Longitude) &&
		*req.Latitude >= -90 && *req.Latitude <= 90 &&
		*req.Longitude >= -180 && *req.Longitude <= 180 &&
		(*req.Latitude != 0 || *req.Longitude != 0)

	if (zoneID == nil || *zoneID == uuid.Nil) && hasExplicitCoords {
		if resolved, zErr := geozone.ResolveZoneForPoint(ctx, r.db, countryID, *req.Latitude, *req.Longitude); zErr == nil && resolved != nil {
			zoneID = resolved
			if countryID == nil {
				var zcid uuid.UUID
				if err := r.db.WithContext(ctx).Raw(`SELECT country_id FROM zones WHERE id = ?`, *zoneID).Scan(&zcid).Error; err == nil && zcid != uuid.Nil {
					countryID = &zcid
				}
			}
		}
	}

	cityID, lng, lat := r.resolveZoneCityAndPoint(ctx, zoneID, countryID)
	if hasExplicitCoords {
		lat = *req.Latitude
		lng = *req.Longitude
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	isVerified := req.IsVerified != nil && *req.IsVerified
	isFeatured := req.IsFeatured != nil && *req.IsFeatured
	isBusy := req.IsBusy != nil && *req.IsBusy

	ownerEmail := strings.ToLower(strings.TrimSpace(req.OwnerEmail))
	ownerPhone := strings.TrimSpace(req.OwnerPhone)
	ownerPassword := strings.TrimSpace(req.OwnerPassword)
	// Fallback to store contact credentials if dedicated owner login fields were left blank,
	// so a newly created store is NEVER silently attached to the logged-in super_admin.
	if ownerEmail == "" && ownerPhone == "" {
		ownerEmail = strings.ToLower(strings.TrimSpace(req.Email))
		ownerPhone = strings.TrimSpace(req.Phone)
	}
	if ownerEmail == "" && ownerPhone == "" {
		return nil, newAdminUserErr(http.StatusBadRequest, "owner_credentials_required", "Merchant portal login phone or email is required (stores cannot be owned by an admin account)")
	}

	var freeDeliveryRadius float64
	if req.FreeDeliveryRadius != nil {
		freeDeliveryRadius = *req.FreeDeliveryRadius
	}
	var freeDeliveryMinOrder int64
	if req.FreeDeliveryMinOrder != nil {
		freeDeliveryMinOrder = *req.FreeDeliveryMinOrder
	}
	var extraPerMileCharge int64
	if req.ExtraPerMileCharge != nil {
		extraPerMileCharge = *req.ExtraPerMileCharge
	}
	var bankAccountJSON *string
	if req.BankAccount != nil {
		b, merr := json.Marshal(req.BankAccount)
		if merr != nil {
			return nil, newAdminUserErr(http.StatusBadRequest, "invalid_bank_account", "Invalid bank_account payload")
		}
		s := string(b)
		bankAccountJSON = &s
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		effectiveOwnerID, ownErr := provisionOrLinkMerchantOwner(
			ctx,
			tx,
			countryID,
			req.OwnerName,
			req.BusinessName,
			ownerEmail,
			ownerPhone,
			ownerPassword,
		)
		if ownErr != nil {
			return ownErr
		}

		storeCurrency := strings.ToUpper(strings.TrimSpace(req.Currency))
		if len(storeCurrency) != 3 && countryID != nil {
			var cc string
			_ = tx.Raw(`SELECT COALESCE(NULLIF(TRIM(currency_code), ''), 'BDT') FROM countries WHERE id = ? LIMIT 1`, *countryID).Scan(&cc).Error
			storeCurrency = strings.ToUpper(strings.TrimSpace(cc))
		}
		if len(storeCurrency) != 3 {
			storeCurrency = "BDT"
		}

		err := tx.Exec(`
			INSERT INTO merchants (
				id, user_id, country_id, currency, business_name, slug, business_type, description,
				logo_url, cover_image_url, phone, email, owner_name, tax_id, vat_rate_override,
				location, full_address, postcode, city_name,
				city_id, zone_id, commission_rate,
				free_delivery_radius, free_delivery_min_order, extra_per_mile_charge, max_delivery_radius, bank_account,
				is_verified, is_featured, is_busy,
				status, prep_time_avg, drug_license_number,
				business_models, landmark, cod_enabled, cod_status,
				meta_title, meta_description, meta_keywords,
				created_at, updated_at
			) VALUES (
				?, ?, ?, ?, ?, ?, ?, ?,
				?, ?, ?, ?, ?, ?, ?,
				ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?, ?, ?,
				?, ?, ?,
				?, ?, ?, ?, ?::jsonb,
				?, ?, ?,
				?, ?, ?,
				?, ?, ?, ?,
				?, ?, ?,
				now(), now()
			)
		`,
			newID,
			effectiveOwnerID,
			countryID,
			storeCurrency,
			strings.TrimSpace(req.BusinessName),
			slug,
			businessType,
			nullIfEmptyString(req.Description),
			nullIfEmptyString(req.LogoURL),
			nullIfEmptyString(req.CoverImageURL),
			nullIfEmptyString(req.Phone),
			nullIfEmptyString(req.Email),
			nullIfEmptyString(req.OwnerName),
			nullIfEmptyString(req.TaxID),
			req.VATRateOverride,
			lng, lat,
			nullIfEmptyString(req.FullAddress),
			nullIfEmptyString(strings.ToUpper(strings.TrimSpace(req.Postcode))),
			nullIfEmptyString(req.CityName),
			cityID,
			zoneID,
			req.CommissionRate,
			freeDeliveryRadius,
			freeDeliveryMinOrder,
			extraPerMileCharge,
			req.MaxDeliveryRadius,
			bankAccountJSON,
			isVerified,
			isFeatured,
			isBusy,
			status,
			req.PrepTimeAvg,
			nullIfEmptyString(req.DrugLicenseNumber),
			bizModels,
			nullIfEmptyString(req.Landmark),
			codEnabled,
			codStatus,
			nullIfEmptyString(strings.TrimSpace(req.MetaTitle)),
			nullIfEmptyString(strings.TrimSpace(req.MetaDescription)),
			storeMetaKeywords,
		).Error
		if err != nil {
			return err
		}
		if req.PendingDocsFollowup != nil && *req.PendingDocsFollowup {
			if err := tx.Exec(`UPDATE merchants SET pending_docs_followup = true WHERE id = ?`, newID).Error; err != nil {
				return err
			}
		}

		for _, catID := range req.GlobalCategoryIDs {
			if catID == uuid.Nil {
				continue
			}
			if err := tx.Exec(`
				INSERT INTO merchant_category_map (merchant_id, category_id)
				VALUES (?, ?)
				ON CONFLICT (merchant_id, category_id) DO NOTHING
			`, newID, catID).Error; err != nil {
				return err
			}
		}

		// Sync virtual service zones (merchant_service_zones)
		svcZoneSet := make(map[uuid.UUID]bool)
		for _, zid := range req.ServiceZoneIDs {
			if zid != uuid.Nil {
				svcZoneSet[zid] = true
			}
		}
		if len(svcZoneSet) == 0 && zoneID != nil && *zoneID != uuid.Nil {
			svcZoneSet[*zoneID] = true
		}
		for zid := range svcZoneSet {
			if err := tx.Exec(`
				INSERT INTO merchant_service_zones (merchant_id, zone_id)
				VALUES (?, ?)
				ON CONFLICT (merchant_id, zone_id) DO NOTHING
			`, newID, zid).Error; err != nil {
				return err
			}
		}

		if len(req.ServiceSlugs) > 0 {
			if err := r.syncMerchantServices(ctx, tx, newID, req.ServiceSlugs, businessType, req.PrimaryServiceIDs, false); err != nil {
				return err
			}
		}

		// Sync fulfillment & Dine-In capabilities (single source of truth)
		cfgPatch := map[string]interface{}{}
		if req.DeliveryEnabled != nil {
			cfgPatch["delivery_enabled"] = *req.DeliveryEnabled
		}
		if req.PickupEnabled != nil {
			cfgPatch["pickup_enabled"] = *req.PickupEnabled
		}
		if len(cfgPatch) > 0 {
			frag, _ := json.Marshal(cfgPatch)
			if err := tx.Exec(`UPDATE merchants SET config = COALESCE(config, '{}'::jsonb) || ?::jsonb WHERE id = ?`, string(frag), newID).Error; err != nil {
				return err
			}
		}
		dineInVal := tablebooking.DefaultDineInForBusinessType(businessType, req.ServiceSlugs)
		if req.DineInEnabled != nil {
			dineInVal = *req.DineInEnabled
		}
		if err := tablebooking.SyncMerchantDineInEnabled(ctx, tx, newID, dineInVal, true); err != nil {
			return err
		}
		if req.BrandID != nil && strings.TrimSpace(*req.BrandID) != "" {
			if bid, bErr := uuid.Parse(strings.TrimSpace(*req.BrandID)); bErr == nil {
				_ = tx.Exec(`UPDATE merchants SET brand_id = ? WHERE id = ?`, bid, newID).Error
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	_ = restaurant.SyncMasterCategoriesForMerchant(ctx, r.db, newID)
	return r.GetStoreByID(ctx, newID)
}

func (r *adminRepo) UpdateStore(ctx context.Context, id uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error) {
	if err := validateStoreBusinessType(ctx, r.db, req.BusinessType); err != nil {
		return nil, err
	}
	businessType := strings.ToLower(strings.TrimSpace(req.BusinessType))

	updates := map[string]interface{}{
		"business_name":       strings.TrimSpace(req.BusinessName),
		"business_type":       businessType,
		"description":         nullIfEmptyString(req.Description),
		"phone":               nullIfEmptyString(req.Phone),
		"email":               nullIfEmptyString(req.Email),
		"owner_name":          nullIfEmptyString(req.OwnerName),
		"tax_id":              nullIfEmptyString(req.TaxID),
		"full_address":        nullIfEmptyString(req.FullAddress),
		"postcode":            nullIfEmptyString(strings.ToUpper(strings.TrimSpace(req.Postcode))),
		"city_name":           nullIfEmptyString(req.CityName),
		"landmark":            nullIfEmptyString(req.Landmark),
		"zone_id":             req.ZoneID,
		"commission_rate":     req.CommissionRate,
		"prep_time_avg":       req.PrepTimeAvg,
		"logo_url":            nullIfEmptyString(req.LogoURL),
		"cover_image_url":     nullIfEmptyString(req.CoverImageURL),
		"drug_license_number": nullIfEmptyString(req.DrugLicenseNumber),
		"meta_title":          nullIfEmptyString(strings.TrimSpace(req.MetaTitle)),
		"meta_description":    nullIfEmptyString(strings.TrimSpace(req.MetaDescription)),
		"updated_at":          time.Now(),
	}
	if strings.TrimSpace(req.Slug) != "" {
		updates["slug"] = r.ensureUniqueSlug(ctx, "merchants", req.Slug, &id)
	}
	if req.MetaKeywords != nil {
		updates["meta_keywords"] = models.StringArr(normalizeSEOKeywords(req.MetaKeywords))
	}
	if req.CountryID != nil && *req.CountryID != uuid.Nil {
		updates["country_id"] = *req.CountryID
		if curOverride := strings.ToUpper(strings.TrimSpace(req.Currency)); len(curOverride) == 3 {
			updates["currency"] = curOverride
		} else {
			var cc string
			if err := r.db.WithContext(ctx).Raw(`SELECT COALESCE(NULLIF(TRIM(currency_code), ''), '') FROM countries WHERE id = ? LIMIT 1`, *req.CountryID).Scan(&cc).Error; err == nil && len(strings.TrimSpace(cc)) == 3 {
				updates["currency"] = strings.ToUpper(strings.TrimSpace(cc))
			}
		}
	} else if curOverride := strings.ToUpper(strings.TrimSpace(req.Currency)); len(curOverride) == 3 {
		updates["currency"] = curOverride
	}
	if req.FreeDeliveryRadius != nil {
		updates["free_delivery_radius"] = *req.FreeDeliveryRadius
	}
	if req.FreeDeliveryMinOrder != nil {
		updates["free_delivery_min_order"] = *req.FreeDeliveryMinOrder
	}
	if req.ExtraPerMileCharge != nil {
		updates["extra_per_mile_charge"] = *req.ExtraPerMileCharge
	}
	if req.MaxDeliveryRadius != nil {
		updates["max_delivery_radius"] = *req.MaxDeliveryRadius
	}
	if req.BankAccount != nil {
		b, merr := json.Marshal(req.BankAccount)
		if merr != nil {
			return nil, newAdminUserErr(http.StatusBadRequest, "invalid_bank_account", "Invalid bank_account payload")
		}
		updates["bank_account"] = gorm.Expr("?::jsonb", string(b))
	}
	if req.BusinessModels != nil {
		bizModels, err := sanitizeBusinessModels(req.BusinessModels)
		if err != nil {
			return nil, err
		}
		updates["business_models"] = bizModels
	}
	if codEnabled, codStatus, hasCOD, err := resolveAdminCODFields(req.CODEnabled, req.CODStatus); err != nil {
		return nil, err
	} else if hasCOD {
		updates["cod_enabled"] = codEnabled
		updates["cod_status"] = codStatus
	}

	hasExplicitCoords := req.Latitude != nil && req.Longitude != nil &&
		!math.IsNaN(*req.Latitude) && !math.IsNaN(*req.Longitude) &&
		*req.Latitude >= -90 && *req.Latitude <= 90 &&
		*req.Longitude >= -180 && *req.Longitude <= 180 &&
		(*req.Latitude != 0 || *req.Longitude != 0)

	if hasExplicitCoords {
		updates["location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.Longitude, *req.Latitude)
		updates["config"] = gorm.Expr("COALESCE(config, '{}'::jsonb) || '{\"needs_location\": false}'::jsonb")
	}

	effectiveZoneID := req.ZoneID
	if (effectiveZoneID == nil || *effectiveZoneID == uuid.Nil) && hasExplicitCoords {
		var existingCountry struct {
			CountryID *uuid.UUID `gorm:"column:country_id"`
		}
		_ = r.db.WithContext(ctx).Table("merchants").Select("country_id").Where("id = ?", id).Take(&existingCountry).Error
		if resolved, zErr := geozone.ResolveZoneForPoint(ctx, r.db, existingCountry.CountryID, *req.Latitude, *req.Longitude); zErr == nil && resolved != nil {
			effectiveZoneID = resolved
			updates["zone_id"] = resolved
		}
	}

	if effectiveZoneID != nil && *effectiveZoneID != uuid.Nil {
		var prevZone struct {
			ZoneID *uuid.UUID `gorm:"column:zone_id"`
		}
		_ = r.db.WithContext(ctx).Table("merchants").Select("zone_id").Where("id = ?", id).Take(&prevZone).Error
		cityID, zLng, zLat := r.resolveZoneCityAndPoint(ctx, effectiveZoneID)
		if cityID != nil {
			updates["city_id"] = cityID
		}
		zoneChanged := prevZone.ZoneID == nil || *prevZone.ZoneID != *effectiveZoneID
		if !hasExplicitCoords && zoneChanged && (zLng != 0 || zLat != 0) {
			updates["location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", zLng, zLat)
			updates["config"] = gorm.Expr("COALESCE(config, '{}'::jsonb) || '{\"needs_location\": false}'::jsonb")
		}
	}
	if req.VATRateOverride != nil {
		updates["vat_rate_override"] = *req.VATRateOverride
	}
	if strings.TrimSpace(req.Status) != "" {
		updates["status"] = strings.TrimSpace(req.Status)
	}
	if req.IsVerified != nil {
		updates["is_verified"] = *req.IsVerified
	}
	if req.IsFeatured != nil {
		updates["is_featured"] = *req.IsFeatured
	}
	if req.IsBusy != nil {
		updates["is_busy"] = *req.IsBusy
	}
	if req.PendingDocsFollowup != nil {
		updates["pending_docs_followup"] = *req.PendingDocsFollowup
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Merchant{}).
			Where("id = ? AND deleted_at IS NULL", id).
			Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if req.GlobalCategoryIDs != nil {
			if err := tx.Exec("DELETE FROM merchant_category_map WHERE merchant_id = ?", id).Error; err != nil {
				return err
			}
			for _, catID := range req.GlobalCategoryIDs {
				if catID == uuid.Nil {
					continue
				}
				if err := tx.Exec(`
					INSERT INTO merchant_category_map (merchant_id, category_id)
					VALUES (?, ?)
					ON CONFLICT (merchant_id, category_id) DO NOTHING
				`, id, catID).Error; err != nil {
					return err
				}
			}
		}

		if req.ServiceZoneIDs != nil {
			if err := tx.Exec("DELETE FROM merchant_service_zones WHERE merchant_id = ?", id).Error; err != nil {
				return err
			}
			for _, zid := range req.ServiceZoneIDs {
				if zid == uuid.Nil {
					continue
				}
				if err := tx.Exec(`
					INSERT INTO merchant_service_zones (merchant_id, zone_id)
					VALUES (?, ?)
					ON CONFLICT (merchant_id, zone_id) DO NOTHING
				`, id, zid).Error; err != nil {
					return err
				}
			}
		}

		if req.ServiceSlugs != nil {
			if err := r.syncMerchantServices(ctx, tx, id, req.ServiceSlugs, businessType, req.PrimaryServiceIDs, true); err != nil {
				return err
			}
		}

		// Sync fulfillment & Dine-In capabilities (single source of truth)
		cfgPatch := map[string]interface{}{}
		if req.DeliveryEnabled != nil {
			cfgPatch["delivery_enabled"] = *req.DeliveryEnabled
		}
		if req.PickupEnabled != nil {
			cfgPatch["pickup_enabled"] = *req.PickupEnabled
		}
		if len(cfgPatch) > 0 {
			frag, _ := json.Marshal(cfgPatch)
			if err := tx.Exec(`UPDATE merchants SET config = COALESCE(config, '{}'::jsonb) || ?::jsonb WHERE id = ?`, string(frag), id).Error; err != nil {
				return err
			}
		}
		if req.DineInEnabled != nil {
			if err := tablebooking.SyncMerchantDineInEnabled(ctx, tx, id, *req.DineInEnabled, true); err != nil {
				return err
			}
		}
		if req.BrandID != nil {
			trimmedBID := strings.TrimSpace(*req.BrandID)
			if trimmedBID == "" {
				_ = tx.Exec(`UPDATE merchants SET brand_id = NULL WHERE id = ?`, id).Error
			} else if bid, bErr := uuid.Parse(trimmedBID); bErr == nil {
				_ = tx.Exec(`UPDATE merchants SET brand_id = ? WHERE id = ?`, bid, id).Error
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	_ = restaurant.SyncMasterCategoriesForMerchant(ctx, r.db, id)
	return r.GetStoreByID(ctx, id)
}

func (r *adminRepo) UpdateStoreStatus(ctx context.Context, id uuid.UUID, status string) (*AdminStoreItem, error) {
	clean := strings.ToLower(strings.TrimSpace(status))
	switch clean {
	case "pending", "active", "suspended", "closed":
	default:
		return nil, fmt.Errorf("invalid store status: %q", status)
	}
	res := r.db.WithContext(ctx).
		Exec("UPDATE merchants SET status = ?, updated_at = now() WHERE id = ? AND deleted_at IS NULL", clean, id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.GetStoreByID(ctx, id)
}

func (r *adminRepo) ReassignStoreZone(ctx context.Context, id uuid.UUID, req *AdminStoreZoneInput) (*AdminStoreItem, error) {
	var zoneRow struct {
		ID       uuid.UUID  `gorm:"column:id"`
		Name     string     `gorm:"column:name"`
		CityID   *uuid.UUID `gorm:"column:city_id"`
		IsActive bool       `gorm:"column:is_active"`
	}
	res := r.db.WithContext(ctx).Raw(`
		SELECT id, name, city_id, is_active FROM zones WHERE id = ?
	`, req.ZoneID).Scan(&zoneRow)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || zoneRow.ID == uuid.Nil {
		return nil, newAdminUserErr(404, "zone_not_found", "Target zone not found")
	}
	if !zoneRow.IsActive {
		return nil, newAdminUserErr(400, "zone_inactive", "Target zone is not active")
	}

	updates := map[string]interface{}{
		"zone_id":    zoneRow.ID,
		"updated_at": time.Now(),
	}
	if zoneRow.CityID != nil && *zoneRow.CityID != uuid.Nil {
		updates["city_id"] = *zoneRow.CityID
	}
	if req.Lat != nil && req.Lng != nil && geozone.IsValidCoord(*req.Lat, *req.Lng) {
		updates["location"] = gorm.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography", *req.Lng, *req.Lat)
		updates["config"] = gorm.Expr("COALESCE(config, '{}'::jsonb) || '{\"needs_location\": false}'::jsonb")
	}

	upd := r.db.WithContext(ctx).Model(&models.Merchant{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(updates)
	if upd.Error != nil {
		return nil, upd.Error
	}
	if upd.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.GetStoreByID(ctx, id)
}

func (r *adminRepo) DeleteStore(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Exec("UPDATE merchants SET deleted_at = now(), status = 'closed', updated_at = now() WHERE id = ? AND deleted_at IS NULL", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ── Service wrappers (with Redis cache invalidation & audit logging) ────────

func (s *adminService) GetGlobalCategories(ctx context.Context) ([]GlobalCategoryItem, error) {
	return s.repo.GetGlobalCategories(ctx)
}

func (s *adminService) GetGlobalCategoriesFiltered(ctx context.Context, filter GlobalCategoryFilter) ([]GlobalCategoryItem, error) {
	return s.repo.GetGlobalCategoriesFiltered(ctx, filter)
}

func (s *adminService) CreateGlobalCategory(ctx context.Context, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	item, err := s.repo.CreateGlobalCategory(ctx, req)
	if err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Global Category Created",
		fmt.Sprintf("Created global store category '%s' (slug: %s)", item.Name, item.Slug),
		"GLOBAL_CATEGORY",
		item.ID.String(),
		"CREATED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return item, nil
}

func (s *adminService) UpdateGlobalCategory(ctx context.Context, id uuid.UUID, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	item, err := s.repo.UpdateGlobalCategory(ctx, id, req)
	if err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Global Category Updated",
		fmt.Sprintf("Updated global store category '%s' (slug: %s)", item.Name, item.Slug),
		"GLOBAL_CATEGORY",
		item.ID.String(),
		"UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return item, nil
}

func (s *adminService) ToggleGlobalCategoryFeatured(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error) {
	return s.repo.ToggleGlobalCategoryFeatured(ctx, id)
}

func (s *adminService) ReorderGlobalCategories(ctx context.Context, items []AdminCuisineReorderItem) error {
	return s.repo.ReorderGlobalCategories(ctx, items)
}

func (s *adminService) ToggleGlobalCategoryStatus(ctx context.Context, id uuid.UUID) (*GlobalCategoryItem, error) {
	item, err := s.repo.ToggleGlobalCategoryStatus(ctx, id)
	if err != nil {
		return nil, err
	}
	badge := "DISABLED"
	badgeColor := "bg-amber-50 text-amber-700 border-amber-200"
	if item.IsActive {
		badge = "ACTIVE"
		badgeColor = "bg-emerald-50 text-emerald-700 border-emerald-200"
	}
	s.logAdminAction(
		ctx,
		"Global Category Status Toggled",
		fmt.Sprintf("Set global category '%s' to %s", item.Name, badge),
		"GLOBAL_CATEGORY",
		item.ID.String(),
		badge,
		badgeColor,
	)
	return item, nil
}

func (s *adminService) DeleteGlobalCategory(ctx context.Context, id uuid.UUID) error {
	existing, _ := s.repo.GetGlobalCategoryByID(ctx, id)
	if err := s.repo.DeleteGlobalCategory(ctx, id); err != nil {
		return err
	}
	name := id.String()
	if existing != nil {
		name = existing.Name
	}
	s.logAdminAction(
		ctx,
		"Global Category Deleted",
		fmt.Sprintf("Deleted global store category '%s'", name),
		"GLOBAL_CATEGORY",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func (s *adminService) GetStores(ctx context.Context) ([]AdminStoreItem, error) {
	return s.repo.GetStores(ctx)
}

func (s *adminService) GetStoreByID(ctx context.Context, id uuid.UUID) (*AdminStoreItem, error) {
	return s.repo.GetStoreByID(ctx, id)
}

func (s *adminService) CreateStore(ctx context.Context, ownerID uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error) {
	store, err := s.repo.CreateStore(ctx, ownerID, req)
	if err != nil {
		return nil, err
	}
	s.logAdminAction(
		ctx,
		"Store Created",
		fmt.Sprintf("Created store '%s' (%s)", store.BusinessName, req.BusinessType),
		"STORE",
		store.ID.String(),
		"CREATED",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)
	return store, nil
}

func (s *adminService) UpdateStore(ctx context.Context, id uuid.UUID, req *AdminStoreFormInput) (*AdminStoreItem, error) {
	store, err := s.repo.UpdateStore(ctx, id, req)
	if err != nil {
		return nil, err
	}
	s.invalidateMerchantMenuCache(ctx, id)
	s.logAdminAction(
		ctx,
		"Store Updated",
		fmt.Sprintf("Updated store '%s' (%s, commission %.2f%%)", store.BusinessName, req.BusinessType, req.CommissionRate),
		"STORE",
		store.ID.String(),
		"UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return store, nil
}

func (s *adminService) UpdateStoreStatus(ctx context.Context, id uuid.UUID, status string) (*AdminStoreItem, error) {
	store, err := s.repo.UpdateStoreStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}
	s.invalidateMerchantMenuCache(ctx, id)
	badge := strings.ToUpper(store.Status)
	badgeColor := "bg-blue-50 text-blue-700 border-blue-200"
	switch store.Status {
	case "active":
		badgeColor = "bg-emerald-50 text-emerald-700 border-emerald-200"
	case "suspended":
		badgeColor = "bg-rose-50 text-rose-700 border-rose-200"
	case "closed":
		badgeColor = "bg-slate-100 text-slate-700 border-slate-200"
	case "pending":
		badgeColor = "bg-amber-50 text-amber-700 border-amber-200"
	}
	s.logAdminAction(
		ctx,
		"Store Status Updated",
		fmt.Sprintf("Changed store '%s' status to '%s'", store.BusinessName, store.Status),
		"STORE",
		store.ID.String(),
		badge,
		badgeColor,
	)
	return store, nil
}

func (s *adminService) ReassignStoreZone(ctx context.Context, id uuid.UUID, req *AdminStoreZoneInput) (*AdminStoreItem, error) {
	store, err := s.repo.ReassignStoreZone(ctx, id, req)
	if err != nil {
		return nil, err
	}
	s.invalidateMerchantMenuCache(ctx, id)
	s.logAdminAction(
		ctx,
		"Store Zone Reassigned",
		fmt.Sprintf("Reassigned store '%s' to zone '%s' (%s)", store.BusinessName, store.ZoneName, req.ZoneID.String()),
		"STORE",
		store.ID.String(),
		"ZONE_UPDATED",
		"bg-blue-50 text-blue-700 border-blue-200",
	)
	return store, nil
}

func (s *adminService) DeleteStore(ctx context.Context, id uuid.UUID) error {
	existing, _ := s.repo.GetStoreByID(ctx, id)
	if err := s.repo.DeleteStore(ctx, id); err != nil {
		return err
	}
	s.invalidateMerchantMenuCache(ctx, id)
	name := id.String()
	if existing != nil {
		name = existing.BusinessName
	}
	s.logAdminAction(
		ctx,
		"Store Deleted",
		fmt.Sprintf("Soft-deleted store '%s' and marked closed", name),
		"STORE",
		id.String(),
		"DELETED",
		"bg-rose-50 text-rose-700 border-rose-200",
	)
	return nil
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// resolveCategoryVertical validates a parent assignment and returns the vertical the node must
// use. A node can never be its own ancestor, and a child always shares its parent's vertical.
// id may be uuid.Nil for a node that does not exist yet.
// normalizeScopeCountryID resolves a Platform Category/Cuisine's Scope + CountryID form fields
// into the country_id to persist. scope="global" always clears to NULL (visible in every
// country); scope="country" uses the submitted countryID as-is (handlers validate it is set
// before this is called); an empty/unrecognized scope (older clients that predate the Scope
// field) falls back to the submitted countryID, or to fallback (the row's current value on an
// update, nil on create) when none was submitted — so omitting the field never silently wipes
// an existing country scope.
func normalizeScopeCountryID(scope string, countryID *uuid.UUID, fallback *uuid.UUID) *uuid.UUID {
	switch strings.TrimSpace(scope) {
	case "global":
		return nil
	case "country":
		return countryID
	default:
		if countryID != nil {
			return countryID
		}
		return fallback
	}
}

func (r *adminRepo) resolveCategoryVertical(ctx context.Context, id uuid.UUID, parentID *uuid.UUID, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		requested = "food"
	}
	if parentID == nil {
		return requested, nil
	}
	if id != uuid.Nil && *parentID == id {
		return "", newAdminUserErr(400, "invalid_parent", "A category cannot be its own parent")
	}
	var parentVertical string
	res := r.db.WithContext(ctx).Raw(`SELECT vertical FROM merchant_categories WHERE id = ?`, *parentID).Scan(&parentVertical)
	if res.Error != nil {
		return "", res.Error
	}
	if res.RowsAffected == 0 {
		return "", newAdminUserErr(400, "invalid_parent", "Parent category not found")
	}
	if id != uuid.Nil {
		var cycle int64
		if err := r.db.WithContext(ctx).Raw(`
			WITH RECURSIVE sub AS (
				SELECT id FROM merchant_categories WHERE parent_id = ?
				UNION
				SELECT c.id FROM merchant_categories c JOIN sub s ON c.parent_id = s.id
			)
			SELECT COUNT(*) FROM sub WHERE id = ?`, id, *parentID).Scan(&cycle).Error; err != nil {
			return "", err
		}
		if cycle > 0 {
			return "", newAdminUserErr(400, "invalid_parent", "A category cannot be moved under one of its own sub-categories")
		}
	}
	return parentVertical, nil
}

// cascadeCategoryVertical keeps every descendant in the same vertical as its ancestor.
func (r *adminRepo) cascadeCategoryVertical(ctx context.Context, id uuid.UUID, vertical string) {
	_ = r.db.WithContext(ctx).Exec(`
		WITH RECURSIVE sub AS (
			SELECT id FROM merchant_categories WHERE parent_id = ?
			UNION
			SELECT c.id FROM merchant_categories c JOIN sub s ON c.parent_id = s.id
		)
		UPDATE merchant_categories SET vertical = ? WHERE id IN (SELECT id FROM sub)`, id, vertical).Error
}
