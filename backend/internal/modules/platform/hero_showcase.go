package platform

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

const heroShowcaseSettingKey = "hero_showcase.config"

type HeroShowcaseItem struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"` // "category" | "product" | "custom"
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	ImageURL    string `json:"image_url"`
	Href        string `json:"href"`
	CountryCode string `json:"country_code"` // "ALL" or ISO2 like "GB", "BD"
	Active      bool   `json:"active"`
}

type HeroAIPrompt struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	TextBn     string `json:"text_bn"`
	SendPrompt string `json:"send_prompt"`
	Active     bool   `json:"active"`
}

type HeroShowcaseConfig struct {
	Enabled                     bool               `json:"enabled"`
	InitialDelaySeconds         int                `json:"initial_delay_seconds"`
	IntervalSeconds             int                `json:"interval_seconds"`
	DurationSeconds             int                `json:"duration_seconds"`
	Items                       []HeroShowcaseItem `json:"items"`
	AIPromptEnabled             bool               `json:"ai_prompt_enabled"`
	AIPromptInitialDelaySeconds int                `json:"ai_prompt_initial_delay_seconds"`
	AIPromptIntervalSeconds     int                `json:"ai_prompt_interval_seconds"`
	AIPromptDisplaySeconds      int                `json:"ai_prompt_display_seconds"`
	AIPrompts                   []HeroAIPrompt     `json:"ai_prompts"`
}

func defaultHeroShowcaseConfig() HeroShowcaseConfig {
	return HeroShowcaseConfig{
		Enabled:                     true,
		InitialDelaySeconds:         3,
		IntervalSeconds:             22,
		DurationSeconds:             14,
		Items:                       []HeroShowcaseItem{},
		AIPromptEnabled:             true,
		AIPromptInitialDelaySeconds: 4,
		AIPromptIntervalSeconds:     24,
		AIPromptDisplaySeconds:      7,
		AIPrompts: []HeroAIPrompt{
			{
				ID:         "nudge-craving",
				Text:       "Craving something hot? Tell me your mood & budget!",
				TextBn:     "গরম কিছু খেতে ইচ্ছা করছে? বাজেট বলুন, সেরাটা খুঁজে দিচ্ছি!",
				SendPrompt: "Recommend something delicious to eat near me right now",
				Active:     true,
			},
			{
				ID:         "nudge-sourcing",
				Text:       "Looking for a rare item? Drop a photo & I'll source it!",
				TextBn:     "কোনো প্রোডাক্ট খুঁজে পাচ্ছেন না? ছবি দিন, আমি খুঁজে এনে দিচ্ছি!",
				SendPrompt: "Help me source a product globally with best price",
				Active:     true,
			},
			{
				ID:         "nudge-grocery",
				Text:       "Need fresh groceries or medicine in 15 mins?",
				TextBn:     "১৫ মিনিটে তাজা গ্রোসারি বা জরুরি ওষুধ লাগবে?",
				SendPrompt: "Show me the fastest grocery and pharmacy stores near me",
				Active:     true,
			},
			{
				ID:         "nudge-ride",
				Text:       "Heading somewhere? Ask me for an instant ride fare!",
				TextBn:     "কোথাও যাবেন? আমাকে গন্তব্য বলুন, সাথে সাথে রাইড ভাড়া দেখিয়ে দিচ্ছি!",
				SendPrompt: "Help me book a ride right now",
				Active:     true,
			},
		},
	}
}

func clampInt(val, minVal, maxVal, fallback int) int {
	if val == 0 && minVal > 0 {
		return fallback
	}
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

func sanitizeHeroShowcaseConfig(in HeroShowcaseConfig) HeroShowcaseConfig {
	def := defaultHeroShowcaseConfig()
	out := HeroShowcaseConfig{
		Enabled:                     in.Enabled,
		InitialDelaySeconds:         clampInt(in.InitialDelaySeconds, 0, 300, def.InitialDelaySeconds),
		IntervalSeconds:             clampInt(in.IntervalSeconds, 5, 600, def.IntervalSeconds),
		DurationSeconds:             clampInt(in.DurationSeconds, 6, 30, def.DurationSeconds),
		Items:                       make([]HeroShowcaseItem, 0, len(in.Items)),
		AIPromptEnabled:             in.AIPromptEnabled,
		AIPromptInitialDelaySeconds: clampInt(in.AIPromptInitialDelaySeconds, 1, 300, def.AIPromptInitialDelaySeconds),
		AIPromptIntervalSeconds:     clampInt(in.AIPromptIntervalSeconds, 8, 600, def.AIPromptIntervalSeconds),
		AIPromptDisplaySeconds:      clampInt(in.AIPromptDisplaySeconds, 3, 20, def.AIPromptDisplaySeconds),
		AIPrompts:                   make([]HeroAIPrompt, 0, len(in.AIPrompts)),
	}

	for _, item := range in.Items {
		title := strings.TrimSpace(item.Title)
		img := strings.TrimSpace(item.ImageURL)
		href := strings.TrimSpace(item.Href)
		if title == "" || img == "" {
			continue
		}
		if href == "" {
			href = "/food"
		}
		if !strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "https://") && !strings.HasPrefix(href, "http://") {
			href = "/" + href
		}
		kind := strings.ToLower(strings.TrimSpace(item.Kind))
		if kind != "category" && kind != "product" && kind != "custom" {
			kind = "custom"
		}
		cc := strings.ToUpper(strings.TrimSpace(item.CountryCode))
		if cc == "" {
			cc = "ALL"
		}
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = uuid.NewString()
		}
		out.Items = append(out.Items, HeroShowcaseItem{
			ID:          id,
			Kind:        kind,
			Title:       title,
			Subtitle:    strings.TrimSpace(item.Subtitle),
			ImageURL:    img,
			Href:        href,
			CountryCode: cc,
			Active:      item.Active,
		})
		if len(out.Items) >= 30 {
			break
		}
	}

	for _, p := range in.AIPrompts {
		text := strings.TrimSpace(p.Text)
		textBn := strings.TrimSpace(p.TextBn)
		if text == "" && textBn == "" {
			continue
		}
		if text == "" {
			text = textBn
		}
		id := strings.TrimSpace(p.ID)
		if id == "" {
			id = uuid.NewString()
		}
		send := strings.TrimSpace(p.SendPrompt)
		if send == "" {
			send = text
		}
		out.AIPrompts = append(out.AIPrompts, HeroAIPrompt{
			ID:         id,
			Text:       text,
			TextBn:     textBn,
			SendPrompt: send,
			Active:     p.Active,
		})
		if len(out.AIPrompts) >= 20 {
			break
		}
	}
	if len(out.AIPrompts) == 0 {
		out.AIPrompts = def.AIPrompts
	}
	return out
}

func (h *Handler) loadHeroShowcaseConfig() HeroShowcaseConfig {
	def := defaultHeroShowcaseConfig()
	if h == nil || h.db == nil {
		return def
	}
	var raw string
	err := h.db.Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, heroShowcaseSettingKey).Scan(&raw).Error
	if err != nil || strings.TrimSpace(raw) == "" {
		return def
	}
	var parsed HeroShowcaseConfig
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return def
	}
	return sanitizeHeroShowcaseConfig(parsed)
}

func (h *Handler) loadFallbackShowcaseItems(countryCode string) []HeroShowcaseItem {
	if h == nil || h.db == nil {
		return nil
	}
	type prodRow struct {
		ID           string `gorm:"column:id"`
		Name         string `gorm:"column:name"`
		ImageURL     string `gorm:"column:image_url"`
		MerchantID   string `gorm:"column:merchant_id"`
		MerchantSlug string `gorm:"column:merchant_slug"`
		MerchantName string `gorm:"column:merchant_name"`
	}
	var rows []prodRow
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	if cc != "" && cc != "ALL" {
		_ = h.db.Raw(`
			SELECT p.id::text, p.name, COALESCE(p.image_urls[1], '') AS image_url,
				   m.id::text AS merchant_id, COALESCE(m.slug, '') AS merchant_slug, COALESCE(m.business_name, '') AS merchant_name
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			LEFT JOIN countries c ON c.id = m.country_id
			WHERE p.deleted_at IS NULL AND p.is_available = true
			  AND m.deleted_at IS NULL AND m.status = 'active'
			  AND array_length(p.image_urls, 1) >= 1
			  AND COALESCE(p.image_urls[1], '') <> ''
			  AND (UPPER(COALESCE(c.code, '')) = ? OR m.country_id IS NULL)
			ORDER BY p.is_featured DESC, p.created_at DESC
			LIMIT 6
		`, cc).Scan(&rows).Error
	}
	if len(rows) == 0 {
		_ = h.db.Raw(`
			SELECT p.id::text, p.name, COALESCE(p.image_urls[1], '') AS image_url,
				   m.id::text AS merchant_id, COALESCE(m.slug, '') AS merchant_slug, COALESCE(m.business_name, '') AS merchant_name
			FROM products p
			JOIN merchants m ON m.id = p.merchant_id
			WHERE p.deleted_at IS NULL AND p.is_available = true
			  AND m.deleted_at IS NULL AND m.status = 'active'
			  AND array_length(p.image_urls, 1) >= 1
			  AND COALESCE(p.image_urls[1], '') <> ''
			ORDER BY p.is_featured DESC, p.created_at DESC
			LIMIT 6
		`).Scan(&rows).Error
	}
	out := make([]HeroShowcaseItem, 0, len(rows))
	for _, r := range rows {
		slugOrID := strings.TrimSpace(r.MerchantSlug)
		if slugOrID == "" {
			slugOrID = r.MerchantID
		}
		out = append(out, HeroShowcaseItem{
			ID:          "auto-" + r.ID,
			Kind:        "product",
			Title:       r.Name,
			Subtitle:    r.MerchantName,
			ImageURL:    r.ImageURL,
			Href:        "/restaurants/" + slugOrID,
			CountryCode: "ALL",
			Active:      true,
		})
	}
	return out
}

func (h *Handler) GetPublicHeroShowcase(w http.ResponseWriter, r *http.Request) {
	cfg := h.loadHeroShowcaseConfig()
	cc := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country")))

	filteredItems := make([]HeroShowcaseItem, 0, len(cfg.Items))
	for _, item := range cfg.Items {
		if !item.Active {
			continue
		}
		if cc != "" && item.CountryCode != "ALL" && item.CountryCode != cc {
			continue
		}
		filteredItems = append(filteredItems, item)
	}
	if len(filteredItems) == 0 && len(cfg.Items) == 0 {
		filteredItems = h.loadFallbackShowcaseItems(cc)
	}

	activePrompts := make([]HeroAIPrompt, 0, len(cfg.AIPrompts))
	for _, p := range cfg.AIPrompts {
		if p.Active {
			activePrompts = append(activePrompts, p)
		}
	}

	cfg.Items = filteredItems
	cfg.AIPrompts = activePrompts
	response.Success(w, http.StatusOK, "", cfg)
}

func (h *Handler) AdminGetHeroShowcase(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "", h.loadHeroShowcaseConfig())
}

func (h *Handler) AdminUpdateHeroShowcase(w http.ResponseWriter, r *http.Request) {
	var body HeroShowcaseConfig
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	sanitized := sanitizeHeroShowcaseConfig(body)
	encoded, err := json.Marshal(sanitized)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to encode hero showcase settings")
		return
	}
	if err := h.db.Exec(`
		INSERT INTO system_settings (key, value, category, description, updated_at)
		VALUES (?, ?, 'homepage', 'Admin-controlled Home Hero floating wave showcase and proactive AI nudges', now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, heroShowcaseSettingKey, string(encoded)).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save hero showcase settings")
		return
	}
	response.Success(w, http.StatusOK, "Hero showcase settings updated", sanitized)
}
