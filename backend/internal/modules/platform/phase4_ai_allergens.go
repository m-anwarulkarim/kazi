package platform

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	aimod "github.com/kazi/delivery-platform/internal/modules/ai"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterPhase4AIRoutes(p chi.Router) {
	// Allergen AI Guard
	p.Get("/allergens/profile", h.GetAllergenProfile)
	p.Put("/allergens/profile", h.UpdateAllergenProfile)
	p.Post("/allergens/check", h.CheckAllergens)

	// AI Photo-to-Order (Multimodal Gemini Vision)
	p.Post("/photo-order", h.AIPhotoToOrder)

	// AI Spending Coach & Generative Bundles
	p.Get("/spending-coach", h.GetAISpendingCoach)
	p.Put("/spending-coach/budget", h.UpdateSpendingBudget)
	p.Get("/bundles", h.ListAICustomBundles)
	p.Post("/bundles/generate", h.GenerateAICustomBundle)
}

func (h *Handler) RegisterPhase4MerchantAllergenRoutes(p chi.Router) {
	p.Get("/my/allergens/products", h.MerchantListAllergenProducts)
	p.Put("/my/products/{productId}/allergens", h.MerchantUpdateProductAllergens)
}

// ── Allergen Normalization & Matching Engine ────────────────────────

type AllergenConflict struct {
	ProductID        uuid.UUID `json:"product_id"`
	ProductName      string    `json:"product_name"`
	MatchedAllergens []string  `json:"matched_allergens"`
	ProductAllergens []string  `json:"product_allergens"`
	Source           string    `json:"source"` // verified_tag | ingredient_inference
	Severity         string    `json:"severity"`
}

var allergenKeywords = map[string][]string{
	"peanuts":   {"peanut", "peanuts", "groundnut", "badam", "বাদাম", "চিনাবাদাম", "satay"},
	"tree_nuts": {"almond", "cashew", "walnut", "pistachio", "hazelnut", "pecan", "kaju", "pesta", "কাজু", "পেস্তা"},
	"dairy":     {"dairy", "milk", "cheese", "butter", "ghee", "cream", "yogurt", "curd", "paneer", "doi", "lassi", "dudh", "ঘি", "দই", "পনির", "দুধ"},
	"shellfish": {"shellfish", "shrimp", "prawn", "crab", "lobster", "chingri", "চিংড়ি", "চিংড়ি", "কাঁকড়া"},
	"gluten":    {"gluten", "wheat", "flour", "bread", "naan", "paratha", "roti", "pasta", "pizza", "burger", "bun", "sandwich", "noodle", "নান", "পরোটা", "রুটি"},
	"egg":       {"egg", "eggs", "omelette", "mayo", "mayonnaise", "dim", "ডিম"},
	"soy":       {"soy", "soya", "tofu", "soybean", "teriyaki", "সয়া"},
	"fish":      {"fish", "hilsa", "ilish", "rui", "katla", "salmon", "tuna", "mach", "মাছ", "ইলিশ"},
	"sesame":    {"sesame", "tahini", "til", "তিল"},
}

var allergenTagSanitizer = regexp.MustCompile(`[^a-z0-9_-]+`)

func sanitizeStringTags(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		clean := strings.TrimSpace(strings.ToLower(s))
		clean = strings.ReplaceAll(clean, " ", "_")
		clean = allergenTagSanitizer.ReplaceAllString(clean, "")
		clean = strings.Trim(clean, "_-")
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}
		out = append(out, clean)
	}
	return out
}

func parseJSONStringSlice(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	return sanitizeStringTags(out)
}

func matchProductAllergens(userAllergens []string, prodAllergens []string, prodName, prodDesc string) (matched []string, source string) {
	if len(userAllergens) == 0 {
		return nil, ""
	}
	matchedSet := make(map[string]struct{})
	verifiedHit := false
	inferredHit := false

	prodTagSet := make(map[string]struct{}, len(prodAllergens))
	for _, pt := range sanitizeStringTags(prodAllergens) {
		prodTagSet[pt] = struct{}{}
	}
	haystack := strings.ToLower(prodName + " " + prodDesc)

	for _, ua := range userAllergens {
		if _, ok := prodTagSet[ua]; ok {
			matchedSet[ua] = struct{}{}
			verifiedHit = true
			continue
		}
		// Synonym check on verified product tags
		syns := allergenKeywords[ua]
		for _, pt := range prodAllergens {
			ptLow := strings.ToLower(pt)
			for _, syn := range syns {
				if strings.Contains(ptLow, syn) {
					matchedSet[ua] = struct{}{}
					verifiedHit = true
					break
				}
			}
		}
		if _, already := matchedSet[ua]; already {
			continue
		}
		// Ingredient keyword inference on product name/description
		if strings.Contains(haystack, ua) {
			matchedSet[ua] = struct{}{}
			inferredHit = true
			continue
		}
		for _, syn := range syns {
			if strings.Contains(haystack, syn) {
				matchedSet[ua] = struct{}{}
				inferredHit = true
				break
			}
		}
	}

	if len(matchedSet) == 0 {
		return nil, ""
	}
	out := make([]string, 0, len(matchedSet))
	for _, ua := range userAllergens {
		if _, ok := matchedSet[ua]; ok {
			out = append(out, ua)
		}
	}
	if verifiedHit {
		return out, "verified_tag"
	}
	if inferredHit {
		return out, "ingredient_inference"
	}
	return out, "verified_tag"
}

func CheckUserAllergenConflicts(ctx context.Context, db *gorm.DB, userID uuid.UUID, productIDs []uuid.UUID) (bool, []AllergenConflict, error) {
	if userID == uuid.Nil || len(productIDs) == 0 {
		return false, nil, nil
	}
	var pref struct {
		AllergenTagsJSON   string `gorm:"column:allergen_tags_json"`
		HardBlockAllergens bool   `gorm:"column:hard_block_allergens"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(allergen_tags, '[]'::jsonb)::text AS allergen_tags_json,
		       COALESCE(hard_block_allergens, true) AS hard_block_allergens
		FROM user_food_preferences WHERE user_id = ? LIMIT 1`, userID,
	).Scan(&pref).Error; err != nil {
		return false, nil, err
	}
	userTags := parseJSONStringSlice(pref.AllergenTagsJSON)
	if len(userTags) == 0 {
		return pref.HardBlockAllergens, nil, nil
	}

	var prods []struct {
		ID            uuid.UUID `gorm:"column:id"`
		Name          string    `gorm:"column:name"`
		Description   string    `gorm:"column:description"`
		AllergensJSON string    `gorm:"column:allergens_json"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(description, '') AS description,
		       COALESCE(array_to_json(allergens), '[]')::text AS allergens_json
		FROM products WHERE id IN ?`, productIDs,
	).Scan(&prods).Error; err != nil {
		return pref.HardBlockAllergens, nil, err
	}

	conflicts := make([]AllergenConflict, 0)
	for _, p := range prods {
		pAllergens := parseJSONStringSlice(p.AllergensJSON)
		matched, src := matchProductAllergens(userTags, pAllergens, p.Name, p.Description)
		if len(matched) > 0 {
			sev := "warning"
			if pref.HardBlockAllergens {
				sev = "blocked"
			}
			conflicts = append(conflicts, AllergenConflict{
				ProductID:        p.ID,
				ProductName:      p.Name,
				MatchedAllergens: matched,
				ProductAllergens: pAllergens,
				Source:           src,
				Severity:         sev,
			})
		}
	}
	return pref.HardBlockAllergens, conflicts, nil
}

// ── 1. Allergen Profile & Live Cart Check ───────────────────────────

func (h *Handler) GetAllergenProfile(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var row struct {
		DietaryJSON        string `gorm:"column:dietary_json"`
		AllergensJSON      string `gorm:"column:allergens_json"`
		HardBlockAllergens bool   `gorm:"column:hard_block_allergens"`
		MonthlyBudgetPaisa int64  `gorm:"column:monthly_budget_paisa"`
		HasRow             int    `gorm:"column:has_row"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT 1 AS has_row,
		       COALESCE(dietary_restrictions, '[]'::jsonb)::text AS dietary_json,
		       COALESCE(allergen_tags, '[]'::jsonb)::text AS allergens_json,
		       COALESCE(hard_block_allergens, true) AS hard_block_allergens,
		       COALESCE(monthly_budget_paisa, 1500000) AS monthly_budget_paisa
		FROM user_food_preferences WHERE user_id = ? LIMIT 1`, uid,
	).Scan(&row)

	hardBlock := true
	budgetPaisa := int64(1500000)
	if row.HasRow == 1 {
		hardBlock = row.HardBlockAllergens
		if row.MonthlyBudgetPaisa > 0 {
			budgetPaisa = row.MonthlyBudgetPaisa
		}
	}

	response.Success(w, http.StatusOK, "Allergen profile", map[string]interface{}{
		"allergen_tags":        parseJSONStringSlice(row.AllergensJSON),
		"dietary_restrictions": parseJSONStringSlice(row.DietaryJSON),
		"hard_block_allergens": hardBlock,
		"monthly_budget_bdt":   float64(budgetPaisa) / 100.0,
		"supported_allergens":  []string{"peanuts", "tree_nuts", "dairy", "shellfish", "gluten", "egg", "soy", "fish", "sesame"},
	})
}

func (h *Handler) UpdateAllergenProfile(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		AllergenTags        []string `json:"allergen_tags"`
		DietaryRestrictions []string `json:"dietary_restrictions"`
		HardBlockAllergens  *bool    `json:"hard_block_allergens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	allergens := sanitizeStringTags(req.AllergenTags)
	dietary := sanitizeStringTags(req.DietaryRestrictions)
	hardBlock := true
	if req.HardBlockAllergens != nil {
		hardBlock = *req.HardBlockAllergens
	}

	allJSON, _ := json.Marshal(allergens)
	dietJSON, _ := json.Marshal(dietary)

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO user_food_preferences (id, user_id, dietary_restrictions, allergen_tags, hard_block_allergens, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?::jsonb, ?::jsonb, ?, now(), now())
		ON CONFLICT (user_id) DO UPDATE
		SET dietary_restrictions = EXCLUDED.dietary_restrictions,
		    allergen_tags = EXCLUDED.allergen_tags,
		    hard_block_allergens = EXCLUDED.hard_block_allergens,
		    updated_at = now()`,
		uid, string(dietJSON), string(allJSON), hardBlock,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update allergen profile: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Allergen guard updated", map[string]interface{}{
		"allergen_tags":        allergens,
		"dietary_restrictions": dietary,
		"hard_block_allergens": hardBlock,
	})
}

func (h *Handler) CheckAllergens(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		ProductIDs []string `json:"product_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	pids := make([]uuid.UUID, 0, len(req.ProductIDs))
	for _, raw := range req.ProductIDs {
		if pid, err := uuid.Parse(strings.TrimSpace(raw)); err == nil {
			pids = append(pids, pid)
		}
	}
	hardBlock, conflicts, err := CheckUserAllergenConflicts(r.Context(), h.db, uid, pids)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Allergen safety check complete", map[string]interface{}{
		"has_conflicts": len(conflicts) > 0,
		"hard_block":    hardBlock && len(conflicts) > 0,
		"conflicts":     conflicts,
	})
}

func (h *Handler) MerchantListAllergenProducts(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	var rows []struct {
		ID            uuid.UUID `json:"id" gorm:"column:id"`
		Name          string    `json:"name" gorm:"column:name"`
		NameBn        *string   `json:"name_bn" gorm:"column:name_bn"`
		Price         int64     `json:"-" gorm:"column:price"`
		PriceBDT      float64   `json:"price_bdt" gorm:"-"`
		IsAvailable   bool      `json:"is_available" gorm:"column:is_available"`
		AllergensJSON string    `json:"-" gorm:"column:allergens_json"`
		Allergens     []string  `json:"allergens" gorm:"-"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, name, name_bn, price, COALESCE(is_available, true) AS is_available,
		       COALESCE(array_to_json(allergens), '[]')::text AS allergens_json
		FROM products
		WHERE merchant_id = ? AND deleted_at IS NULL
		ORDER BY name ASC LIMIT 100`, acc.MerchantID,
	).Scan(&rows)
	for i := range rows {
		rows[i].PriceBDT = float64(rows[i].Price) / 100.0
		rows[i].Allergens = parseJSONStringSlice(rows[i].AllergensJSON)
	}
	response.Success(w, http.StatusOK, "Merchant product allergen tags", rows)
}

func (h *Handler) MerchantUpdateProductAllergens(w http.ResponseWriter, r *http.Request) {
	acc := h.merchantFixAccessFor(r, "")
	if !merchantFixGate(w, acc, merchantFixRoleOwner, merchantFixRoleManager, merchantFixRoleAdmin) {
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_product", "Invalid product ID", "পণ্যের আইডি সঠিক নয়")
		return
	}
	var req struct {
		Allergens []string `json:"allergens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "অবৈধ রিকোয়েস্ট")
		return
	}
	clean := sanitizeStringTags(req.Allergens)
	joined := strings.Join(clean, ",")
	if err := h.db.WithContext(r.Context()).Exec(`
		UPDATE products
		SET allergens = COALESCE(string_to_array(NULLIF(?, ''), ','), '{}'::varchar[]),
		    updated_at = now()
		WHERE id = ? AND merchant_id = ?`,
		joined, pid, acc.MerchantID,
	).Error; err != nil {
		merchantFixInternal(w, "product allergen update", err)
		return
	}
	response.Success(w, http.StatusOK, "Allergen tags updated", map[string]interface{}{
		"product_id": pid,
		"allergens":  clean,
	})
}

// ── 2. AI Photo-to-Order (Gemini Multimodal Vision + Live Catalog) ──

func decodeImageDataURI(rawBase64, mimeType string) ([]byte, string, error) {
	s := strings.TrimSpace(rawBase64)
	if s == "" {
		return nil, "", fmt.Errorf("image_base64 is required")
	}
	detectedMime := strings.TrimSpace(mimeType)
	if strings.HasPrefix(s, "data:") {
		if idx := strings.Index(s, ";base64,"); idx > 5 {
			detectedMime = s[5:idx]
			s = s[idx+8:]
		}
	}
	if detectedMime == "" {
		detectedMime = "image/jpeg"
	}
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return nil, "", fmt.Errorf("invalid base64 image payload")
		}
	}
	if len(decoded) == 0 {
		return nil, "", fmt.Errorf("empty image payload")
	}
	if len(decoded) > 6*1024*1024 {
		return nil, "", fmt.Errorf("image size exceeds 6MB limit")
	}
	return decoded, detectedMime, nil
}

func extractJSONObject(text string) string {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		return text[start : end+1]
	}
	return ""
}

func (h *Handler) AIPhotoToOrder(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	uid := middleware.GetUserID(r)
	var req struct {
		ImageBase64 string `json:"image_base64"`
		MimeType    string `json:"mime_type"`
		Hint        string `json:"hint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	imgBytes, mimeType, err := decodeImageDataURI(req.ImageBase64, req.MimeType)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	type visionParsed struct {
		DetectedDish      string   `json:"detected_dish"`
		DetectedDishBn    string   `json:"detected_dish_bn"`
		Category          string   `json:"category"`
		Keywords          []string `json:"keywords"`
		PossibleAllergens []string `json:"possible_allergens"`
		Confidence        float64  `json:"confidence"`
	}

	parsed := visionParsed{}
	visionMode := "smart_fallback"
	auditStatus := "fallback"

	if h.ai != nil && h.ai.Provider() != nil {
		if va, ok := h.ai.Provider().(aicore.VisionAnalyzer); ok && h.ai.Provider().IsAvailable() {
			prompt := "Identify the main food dish, beverage, or grocery item shown in this image. Respond strictly in valid JSON with keys: detected_dish (English string), detected_dish_bn (Bengali string), category (one of food/grocery/beverage/dessert), keywords (array of 3-5 lowercase search keywords), possible_allergens (array from peanuts,tree_nuts,dairy,shellfish,gluten,egg,soy,fish,sesame), confidence (number 0-1)."
			if strings.TrimSpace(req.Hint) != "" {
				prompt += " User hint: " + strings.TrimSpace(req.Hint)
			}
			sys := "You are KAZI SuperApp Multimodal Food & Grocery Vision AI for Bangladesh. Output strict JSON only."
			rawResp, vErr := va.AnalyzeImage(r.Context(), imgBytes, mimeType, prompt, sys)
			if vErr == nil && strings.TrimSpace(rawResp) != "" {
				if jStr := extractJSONObject(rawResp); jStr != "" {
					if uErr := json.Unmarshal([]byte(jStr), &parsed); uErr == nil && strings.TrimSpace(parsed.DetectedDish) != "" {
						visionMode = "gemini_vision"
						auditStatus = "success"
					}
				}
			} else if vErr != nil {
				auditStatus = "error"
			}
		}
	}

	// Deterministic smart fallback when Gemini key isn't active or hint is given
	if strings.TrimSpace(parsed.DetectedDish) == "" {
		hint := strings.TrimSpace(req.Hint)
		if hint != "" {
			parsed.DetectedDish = hint
			parsed.DetectedDishBn = hint + " (স্মার্ট শনাক্ত)"
			parsed.Keywords = sanitizeStringTags(strings.Fields(strings.ToLower(hint)))
			if len(parsed.Keywords) == 0 {
				parsed.Keywords = []string{strings.ToLower(hint)}
			}
		} else {
			parsed.DetectedDish = "Popular Signature Dish"
			parsed.DetectedDishBn = "জনপ্রিয় খাবার ও গ্রোসারি ম্যাচ"
			parsed.Keywords = []string{"biryani", "burger", "chicken", "pizza", "rice"}
		}
		parsed.Category = "food"
		parsed.Confidence = 0.72
	}

	keywords := make([]string, 0, len(parsed.Keywords)+2)
	for _, kw := range parsed.Keywords {
		if k := strings.TrimSpace(strings.ToLower(kw)); k != "" {
			keywords = append(keywords, k)
		}
	}
	for _, tok := range strings.Fields(strings.ToLower(parsed.DetectedDish)) {
		if len(tok) >= 3 {
			keywords = append(keywords, tok)
		}
	}
	if len(keywords) == 0 {
		keywords = []string{"biryani", "chicken"}
	}

	// Search live DB products matching extracted visual keywords
	var matches []struct {
		ID            uuid.UUID `json:"product_id" gorm:"column:id"`
		MerchantID    uuid.UUID `json:"merchant_id" gorm:"column:merchant_id"`
		MerchantName  string    `json:"merchant_name" gorm:"column:merchant_name"`
		Name          string    `json:"name" gorm:"column:name"`
		NameBn        *string   `json:"name_bn" gorm:"column:name_bn"`
		Description   string    `json:"description" gorm:"column:description"`
		Price         int64     `json:"-" gorm:"column:price"`
		PriceBDT      float64   `json:"price_bdt" gorm:"-"`
		ImageURL      string    `json:"image_url" gorm:"column:image_url"`
		AllergensJSON string    `json:"-" gorm:"column:allergens_json"`
		Allergens     []string  `json:"allergens" gorm:"-"`
		ConflictTags  []string  `json:"matched_allergens" gorm:"-"`
		HasConflict   bool      `json:"has_allergen_conflict" gorm:"-"`
	}

	var orClauses []string
	var args []interface{}
	for i, kw := range keywords {
		if i >= 6 {
			break
		}
		like := "%" + kw + "%"
		orClauses = append(orClauses, "(p.name ILIKE ? OR COALESCE(p.name_bn,'') ILIKE ? OR COALESCE(p.description,'') ILIKE ? OR m.business_name ILIKE ?)")
		args = append(args, like, like, like, like)
	}
	whereClause := strings.Join(orClauses, " OR ")
	sql := fmt.Sprintf(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
		       p.name, p.name_bn, COALESCE(p.description, '') AS description,
		       p.price, COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(array_to_json(p.allergens), '[]')::text AS allergens_json
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL AND COALESCE(p.is_available, true) = true AND m.deleted_at IS NULL
		  AND (%s)
		ORDER BY COALESCE(p.is_featured, false) DESC, p.price ASC
		LIMIT 12`, whereClause)
	_ = h.db.WithContext(r.Context()).Raw(sql, args...).Scan(&matches)

	// Broaden to featured items if exact visual keyword didn't match store inventory
	if len(matches) == 0 {
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
			       p.name, p.name_bn, COALESCE(p.description, '') AS description,
			       p.price, COALESCE(p.image_urls[1], '') AS image_url,
			       COALESCE(array_to_json(p.allergens), '[]')::text AS allergens_json
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.deleted_at IS NULL AND COALESCE(p.is_available, true) = true AND m.deleted_at IS NULL
			ORDER BY COALESCE(p.is_featured, false) DESC, p.created_at DESC
			LIMIT 8`,
		).Scan(&matches)
	}

	// Enrich with user allergen guard
	pids := make([]uuid.UUID, 0, len(matches))
	for _, m := range matches {
		pids = append(pids, m.ID)
	}
	hardBlock, conflicts, _ := CheckUserAllergenConflicts(r.Context(), h.db, uid, pids)
	conflictMap := make(map[uuid.UUID][]string, len(conflicts))
	for _, c := range conflicts {
		conflictMap[c.ProductID] = c.MatchedAllergens
	}
	for i := range matches {
		matches[i].PriceBDT = float64(matches[i].Price) / 100.0
		matches[i].Allergens = parseJSONStringSlice(matches[i].AllergensJSON)
		if cm, ok := conflictMap[matches[i].ID]; ok {
			matches[i].ConflictTags = cm
			matches[i].HasConflict = true
		} else {
			matches[i].ConflictTags = []string{}
		}
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "photo_to_order",
		Prompt:    fmt.Sprintf("mime=%s,bytes=%d,hint=%s", mimeType, len(imgBytes), req.Hint),
		Response:  fmt.Sprintf("dish=%s,matches=%d,mode=%s", parsed.DetectedDish, len(matches), visionMode),
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})

	response.Success(w, http.StatusOK, "Photo analyzed", map[string]interface{}{
		"detected_dish":      parsed.DetectedDish,
		"detected_dish_bn":   parsed.DetectedDishBn,
		"category":           parsed.Category,
		"keywords":           keywords,
		"possible_allergens": parsed.PossibleAllergens,
		"confidence":         parsed.Confidence,
		"vision_mode":        visionMode,
		"hard_block_enabled": hardBlock,
		"matches":            matches,
	})
}

// ── 3. AI Spending Coach & Generative Bundles ───────────────────────

func (h *Handler) GetAISpendingCoach(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)

	var budgetRow struct {
		MonthlyBudgetPaisa int64 `gorm:"column:monthly_budget_paisa"`
		HasRow             int   `gorm:"column:has_row"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT 1 AS has_row, COALESCE(monthly_budget_paisa, 1500000) AS monthly_budget_paisa
		FROM user_food_preferences WHERE user_id = ? LIMIT 1`, uid,
	).Scan(&budgetRow)
	budgetPaisa := int64(1500000)
	if budgetRow.HasRow == 1 && budgetRow.MonthlyBudgetPaisa > 0 {
		budgetPaisa = budgetRow.MonthlyBudgetPaisa
	}

	var curStats struct {
		TotalSpentPaisa  int64 `gorm:"column:total_spent_paisa"`
		OrderCount       int64 `gorm:"column:order_count"`
		TotalSavedPaisa  int64 `gorm:"column:total_saved_paisa"`
		DeliveryFeePaisa int64 `gorm:"column:delivery_fee_paisa"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(SUM(total_amount), 0) AS total_spent_paisa,
		       COUNT(*) AS order_count,
		       COALESCE(SUM(discount_amount), 0) AS total_saved_paisa,
		       COALESCE(SUM(delivery_fee), 0) AS delivery_fee_paisa
		FROM orders
		WHERE user_id = ? AND status NOT IN ('cancelled')
		  AND created_at >= now() - interval '30 days'`, uid,
	).Scan(&curStats)

	var prevStats struct {
		TotalSpentPaisa int64 `gorm:"column:total_spent_paisa"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(SUM(total_amount), 0) AS total_spent_paisa
		FROM orders
		WHERE user_id = ? AND status NOT IN ('cancelled')
		  AND created_at >= now() - interval '60 days'
		  AND created_at < now() - interval '30 days'`, uid,
	).Scan(&prevStats)

	var catBreakdown []struct {
		Category   string  `json:"category" gorm:"column:category"`
		TotalPaisa int64   `json:"-" gorm:"column:total_paisa"`
		TotalBDT   float64 `json:"total_bdt" gorm:"-"`
		Orders     int64   `json:"orders" gorm:"column:orders"`
		SharePct   float64 `json:"share_pct" gorm:"-"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(m.business_type, 'food') AS category,
		       COALESCE(SUM(o.total_amount), 0) AS total_paisa,
		       COUNT(*) AS orders
		FROM orders o
		JOIN merchants m ON m.id = o.merchant_id
		WHERE o.user_id = ? AND o.status NOT IN ('cancelled')
		  AND o.created_at >= now() - interval '30 days'
		GROUP BY COALESCE(m.business_type, 'food')
		ORDER BY total_paisa DESC`, uid,
	).Scan(&catBreakdown)

	for i := range catBreakdown {
		catBreakdown[i].TotalBDT = float64(catBreakdown[i].TotalPaisa) / 100.0
		if curStats.TotalSpentPaisa > 0 {
			catBreakdown[i].SharePct = math.Round(float64(catBreakdown[i].TotalPaisa)*1000.0/float64(curStats.TotalSpentPaisa)) / 10.0
		}
	}

	spentBDT := float64(curStats.TotalSpentPaisa) / 100.0
	budgetBDT := float64(budgetPaisa) / 100.0
	prevBDT := float64(prevStats.TotalSpentPaisa) / 100.0
	savedBDT := float64(curStats.TotalSavedPaisa) / 100.0
	delFeeBDT := float64(curStats.DeliveryFeePaisa) / 100.0
	budgetUsedPct := 0.0
	if budgetBDT > 0 {
		budgetUsedPct = math.Round((spentBDT/budgetBDT)*1000.0) / 10.0
	}
	avgOrderBDT := 0.0
	if curStats.OrderCount > 0 {
		avgOrderBDT = math.Round((spentBDT/float64(curStats.OrderCount))*100.0) / 100.0
	}

	tips := make([]string, 0, 3)
	if budgetUsedPct > 90 {
		tips = append(tips, fmt.Sprintf("আপনার মাসিক বাজেটের %.1f%% ব্যবহৃত হয়েছে — সাবস্ক্রিপশন বক্স বা Pickup মোডে ২০%% পর্যন্ত সাশ্রয় করতে পারেন।", budgetUsedPct))
	} else {
		tips = append(tips, fmt.Sprintf("চমৎকার! আপনি নির্ধারিত ৳%.0f বাজেটের মধ্যে (%.1f%% ব্যবহার) সুশৃঙ্খলভাবে খরচ করছেন।", budgetBDT, budgetUsedPct))
	}
	if delFeeBDT > 200 {
		tips = append(tips, fmt.Sprintf("গত ৩০ দিনে ডেলিভারি ফি বাবদ ৳%.0f খরচ হয়েছে — KAZI Plus বা সাপ্তাহিক সাবস্ক্রিপশন বক্স নিলে ডেলিভারি চার্জ বাঁচবে।", delFeeBDT))
	}
	if savedBDT > 0 {
		tips = append(tips, fmt.Sprintf("কুপন ও অফার ব্যবহার করে আপনি ইতোমধ্যে ৳%.0f সাশ্রয় করেছেন!", savedBDT))
	} else {
		tips = append(tips, "চেকআউটে 'Smart Best Coupon' ফিচার ব্যবহার করলে প্রতিটি অর্ডারে সর্বোচ্চ ছাড় অটো-অ্যাপ্লাই হবে।")
	}

	coachNote := strings.Join(tips, " ")
	if h.ai != nil && h.ai.Provider() != nil && h.ai.Provider().IsAvailable() && curStats.OrderCount > 0 {
		prompt := fmt.Sprintf("30-day user spending: spent=৳%.0f, budget=৳%.0f (%.1f%%), orders=%d, saved=৳%.0f, deliveryFees=৳%.0f, previous30d=৳%.0f. Give 2 ultra-concise practical Bengali spending tips.",
			spentBDT, budgetBDT, budgetUsedPct, curStats.OrderCount, savedBDT, delFeeBDT, prevBDT)
		if gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), prompt, "You are KAZI SuperApp AI Financial & Spending Coach. Reply concisely in Bengali."); err == nil && strings.TrimSpace(gen) != "" {
			coachNote = gen
		}
	}

	response.Success(w, http.StatusOK, "AI Spending Coach overview", map[string]interface{}{
		"spent_30d_bdt":      spentBDT,
		"prev_30d_bdt":       prevBDT,
		"monthly_budget_bdt": budgetBDT,
		"budget_used_pct":    budgetUsedPct,
		"order_count_30d":    curStats.OrderCount,
		"avg_order_bdt":      avgOrderBDT,
		"discount_saved_bdt": savedBDT,
		"delivery_fees_bdt":  delFeeBDT,
		"category_breakdown": catBreakdown,
		"tips":               tips,
		"coach_summary":      coachNote,
	})
}

func (h *Handler) UpdateSpendingBudget(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		MonthlyBudgetBDT float64 `json:"monthly_budget_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MonthlyBudgetBDT < 100 {
		response.Error(w, http.StatusBadRequest, "Valid monthly_budget_bdt (>= 100) is required")
		return
	}
	paisa := int64(math.Round(req.MonthlyBudgetBDT * 100))
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO user_food_preferences (id, user_id, monthly_budget_paisa, created_at, updated_at)
		VALUES (gen_random_uuid(), ?, ?, now(), now())
		ON CONFLICT (user_id) DO UPDATE
		SET monthly_budget_paisa = EXCLUDED.monthly_budget_paisa,
		    updated_at = now()`,
		uid, paisa,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Monthly budget updated", map[string]float64{
		"monthly_budget_bdt": req.MonthlyBudgetBDT,
	})
}

func (h *Handler) ListAICustomBundles(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID          uuid.UUID       `json:"id"`
		Occasion    string          `json:"occasion"`
		BudgetPaisa int64           `json:"-" gorm:"column:budget_paisa"`
		BudgetBDT   float64         `json:"budget_bdt" gorm:"-"`
		Title       string          `json:"title"`
		Summary     string          `json:"summary"`
		Items       json.RawMessage `json:"items"`
		TotalPaisa  int64           `json:"-" gorm:"column:total_paisa"`
		TotalBDT    float64         `json:"total_bdt" gorm:"-"`
		CreatedAt   time.Time       `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, occasion, budget_paisa, title, COALESCE(summary, '') AS summary, items, total_paisa, created_at
		FROM ai_custom_bundles
		WHERE user_id = ?
		ORDER BY created_at DESC LIMIT 10`, uid,
	).Scan(&rows)
	for i := range rows {
		rows[i].BudgetBDT = float64(rows[i].BudgetPaisa) / 100.0
		rows[i].TotalBDT = float64(rows[i].TotalPaisa) / 100.0
	}
	response.Success(w, http.StatusOK, "AI custom bundles", rows)
}

func (h *Handler) GenerateAICustomBundle(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	uid := middleware.GetUserID(r)
	var req struct {
		Occasion         string   `json:"occasion"`
		BudgetBDT        float64  `json:"budget_bdt"`
		GuestCount       int      `json:"guest_count"`
		ExcludeAllergens []string `json:"exclude_allergens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	occ := strings.TrimSpace(req.Occasion)
	if occ == "" {
		occ = "Family Dinner & Hangout"
	}
	budgetBDT := req.BudgetBDT
	if budgetBDT <= 0 {
		budgetBDT = 1200
	}
	budgetPaisa := int64(math.Round(budgetBDT * 100))

	// Load user allergen profile + merge request exclusions
	var pref struct {
		AllergensJSON string `gorm:"column:allergens_json"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(allergen_tags, '[]'::jsonb)::text AS allergens_json
		FROM user_food_preferences WHERE user_id = ? LIMIT 1`, uid,
	).Scan(&pref)
	userAllergens := sanitizeStringTags(append(parseJSONStringSlice(pref.AllergensJSON), req.ExcludeAllergens...))

	var candidates []struct {
		ID            uuid.UUID `gorm:"column:id"`
		MerchantID    uuid.UUID `gorm:"column:merchant_id"`
		MerchantName  string    `gorm:"column:merchant_name"`
		Name          string    `gorm:"column:name"`
		Description   string    `gorm:"column:description"`
		Price         int64     `gorm:"column:price"`
		ImageURL      string    `gorm:"column:image_url"`
		AllergensJSON string    `gorm:"column:allergens_json"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Store') AS merchant_name,
		       p.name, COALESCE(p.description, '') AS description, p.price,
		       COALESCE(p.image_urls[1], '') AS image_url,
		       COALESCE(array_to_json(p.allergens), '[]')::text AS allergens_json
		FROM products p
		JOIN merchants m ON m.id = p.merchant_id
		WHERE p.deleted_at IS NULL AND COALESCE(p.is_available, true) = true
		  AND m.deleted_at IS NULL AND p.price > 0 AND p.price <= ?
		ORDER BY COALESCE(p.is_featured, false) DESC, p.price ASC
		LIMIT 60`, budgetPaisa,
	).Scan(&candidates)

	type bundleItem struct {
		ProductID    uuid.UUID `json:"product_id"`
		MerchantID   uuid.UUID `json:"merchant_id"`
		MerchantName string    `json:"merchant_name"`
		Name         string    `json:"name"`
		Quantity     int       `json:"quantity"`
		PriceBDT     float64   `json:"price_bdt"`
		ImageURL     string    `json:"image_url"`
		Allergens    []string  `json:"allergens"`
	}

	selected := make([]bundleItem, 0, 6)
	var totalPaisa int64
	for _, c := range candidates {
		pTags := parseJSONStringSlice(c.AllergensJSON)
		matched, _ := matchProductAllergens(userAllergens, pTags, c.Name, c.Description)
		if len(matched) > 0 {
			continue // Filter out allergen conflicts cleanly
		}
		if totalPaisa+c.Price > budgetPaisa && len(selected) > 0 {
			continue
		}
		selected = append(selected, bundleItem{
			ProductID:    c.ID,
			MerchantID:   c.MerchantID,
			MerchantName: c.MerchantName,
			Name:         c.Name,
			Quantity:     1,
			PriceBDT:     float64(c.Price) / 100.0,
			ImageURL:     c.ImageURL,
			Allergens:    pTags,
		})
		totalPaisa += c.Price
		if len(selected) >= 5 {
			break
		}
	}

	if len(selected) == 0 {
		response.Error(w, http.StatusBadRequest, "আপনার বাজেট ও অ্যালার্জেন ফিল্টারে উপযুক্ত কোনো পণ্য পাওয়া যায়নি")
		return
	}

	title := fmt.Sprintf("KAZI %s Combo", occ)
	summary := fmt.Sprintf("%s উপলক্ষে আপনার ৳%.0f বাজেটের মধ্যে %dটি নিরাপদ আইটেম দিয়ে সাজানো স্পেশাল বান্ডেল (মোট ৳%.0f)।", occ, budgetBDT, len(selected), float64(totalPaisa)/100.0)
	auditStatus := "fallback"
	if h.ai != nil && h.ai.Provider() != nil && h.ai.Provider().IsAvailable() {
		itemNames := make([]string, 0, len(selected))
		for _, it := range selected {
			itemNames = append(itemNames, it.Name)
		}
		prompt := fmt.Sprintf("Occasion: %s, Budget: ৳%.0f, Items: %s. Write 1 appetizing 2-sentence Bengali bundle description.", occ, float64(totalPaisa)/100.0, strings.Join(itemNames, ", "))
		if gen, err := h.ai.GenerateContent(aimod.WithSkipAudit(r.Context()), prompt, "You are KAZI SuperApp AI Gift & Bundle Curator in Bengali."); err == nil && strings.TrimSpace(gen) != "" {
			summary = gen
			auditStatus = "success"
		}
	}

	bundleID := uuid.New()
	itemsJSON, _ := json.Marshal(selected)
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO ai_custom_bundles (id, user_id, occasion, budget_paisa, title, summary, items, total_paisa, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, ?, now())`,
		bundleID, uid, occ, budgetPaisa, title, summary, string(itemsJSON), totalPaisa,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.recordAIAuditFull(r, aiAuditMeta{
		Feature:   "generative_bundle",
		Prompt:    fmt.Sprintf("occasion=%s,budget=%.0f", occ, budgetBDT),
		Response:  fmt.Sprintf("items=%d,total=%.0f", len(selected), float64(totalPaisa)/100.0),
		LatencyMs: time.Since(start).Milliseconds(),
		Status:    auditStatus,
	})

	response.Success(w, http.StatusCreated, "AI Custom Bundle ready", map[string]interface{}{
		"id":         bundleID,
		"occasion":   occ,
		"title":      title,
		"summary":    summary,
		"budget_bdt": budgetBDT,
		"total_bdt":  float64(totalPaisa) / 100.0,
		"items":      selected,
	})
}
