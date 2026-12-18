package catalogspell

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"gorm.io/gorm"
)

var multiSpaceRe = regexp.MustCompile(`\s+`)

// SpellingSettings holds Admin-controlled settings for the Universal Spelling Guard.
type SpellingSettings struct {
	AIMode                      string `json:"spelling_ai_mode"`
	AutoRegisterCanonicalMaster bool   `json:"auto_register_canonical_master"`
}

// MasterCandidate is a fuzzy or exact match from master_products.
type MasterCandidate struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	NameBn       string    `json:"name_bn,omitempty"`
	ShortName    string    `json:"short_name,omitempty"`
	Description  string    `json:"description,omitempty"`
	Unit         string    `json:"unit,omitempty"`
	ImageURL     string    `json:"image_url,omitempty"`
	DefaultPrice int64     `json:"default_price,omitempty"`
	Vertical     string    `json:"vertical,omitempty"`
	Similarity   float64   `json:"similarity"`
}

// LocalMatchResult is returned by GET /api/v1/catalog/spelling/local-match (0 AI tokens).
type LocalMatchResult struct {
	ExactMatch         *MasterCandidate  `json:"exact_match,omitempty"`
	TopSuggestion      *MasterCandidate  `json:"top_suggestion,omitempty"`
	IsLikelyTypo       bool              `json:"is_likely_typo"`
	Candidates         []MasterCandidate `json:"candidates"`
	SuggestedShortName string            `json:"suggested_short_name"`
	Cached             bool              `json:"cached"`
	CacheSource        string            `json:"cache_source,omitempty"`
	AIMode             string            `json:"ai_mode"`
}

// AIVerifyRequest is the payload for POST /api/v1/catalog/spelling/ai-verify.
type AIVerifyRequest struct {
	Name         string `json:"name"`
	Vertical     string `json:"vertical,omitempty"`
	CategoryName string `json:"category_name,omitempty"`
}

// AIVerifyResult is returned by POST /api/v1/catalog/spelling/ai-verify.
type AIVerifyResult struct {
	CanonicalName      string     `json:"canonical_name"`
	CanonicalNameBn    string     `json:"canonical_name_bn,omitempty"`
	SuggestedShortName string     `json:"suggested_short_name"`
	IsTypo             bool       `json:"is_typo"`
	Confidence         float64    `json:"confidence"`
	MasterProductID    *uuid.UUID `json:"master_product_id,omitempty"`
	Source             string     `json:"source"`
	Cached             bool       `json:"cached"`
	TokensUsed         int        `json:"tokens_used"`
}

type cacheRow struct {
	NormalizedInput    string     `gorm:"column:normalized_input"`
	CanonicalName      string     `gorm:"column:canonical_name"`
	CanonicalNameBn    string     `gorm:"column:canonical_name_bn"`
	SuggestedShortName string     `gorm:"column:suggested_short_name"`
	Vertical           string     `gorm:"column:vertical"`
	IsTypo             bool       `gorm:"column:is_typo"`
	Confidence         float64    `gorm:"column:confidence"`
	MasterProductID    *uuid.UUID `gorm:"column:master_product_id"`
	Source             string     `gorm:"column:source"`
}

type Service struct {
	db         *gorm.DB
	aiProvider aicore.AIProvider
	// Optional test hook for unit tests without live DB
	cacheLookupFn func(ctx context.Context, norm string) (*cacheRow, bool)
}

func NewService(db *gorm.DB, provider aicore.AIProvider) *Service {
	return &Service{db: db, aiProvider: provider}
}

// NormalizeInput lowercases, trims, and collapses internal whitespace.
func NormalizeInput(raw string) string {
	cleaned := strings.TrimSpace(multiSpaceRe.ReplaceAllString(raw, " "))
	return strings.ToLower(cleaned)
}

// GenerateShortCode builds a concise uppercase kitchen/store code (e.g. "Chicken Korma" -> "CK", "Biryani" -> "BIR").
func GenerateShortCode(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	words := multiSpaceRe.Split(trimmed, -1)
	var letters []rune
	for _, w := range words {
		for _, r := range w {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				if r <= unicode.MaxASCII {
					letters = append(letters, unicode.ToUpper(r))
				}
				break
			}
		}
		if len(letters) >= 6 {
			break
		}
	}
	if len(letters) == 1 && len(words) == 1 {
		// Single word like "Biryani" -> "BIR"
		letters = letters[:0]
		for _, r := range words[0] {
			if (unicode.IsLetter(r) || unicode.IsDigit(r)) && r <= unicode.MaxASCII {
				letters = append(letters, unicode.ToUpper(r))
				if len(letters) >= 3 {
					break
				}
			}
		}
	}
	if len(letters) > 6 {
		letters = letters[:6]
	}
	return string(letters)
}

func (s *Service) GetSpellingSettings(ctx context.Context) SpellingSettings {
	cfg := SpellingSettings{AIMode: "on_demand", AutoRegisterCanonicalMaster: true}
	if s == nil || s.db == nil {
		return cfg
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = s.db.WithContext(ctx).Raw(
		`SELECT key, value FROM system_settings WHERE key IN ('catalog.spelling_ai_mode', 'catalog.auto_register_canonical_master')`,
	).Scan(&rows).Error
	for _, r := range rows {
		var strVal string
		if json.Unmarshal([]byte(r.Value), &strVal) == nil {
			if r.Key == "catalog.spelling_ai_mode" && (strVal == "on_demand" || strVal == "auto_on_save_unknown" || strVal == "local_only") {
				cfg.AIMode = strVal
			}
			continue
		}
		if r.Key == "catalog.spelling_ai_mode" {
			v := strings.Trim(strings.TrimSpace(r.Value), `"`)
			if v == "on_demand" || v == "auto_on_save_unknown" || v == "local_only" {
				cfg.AIMode = v
			}
		}
		if r.Key == "catalog.auto_register_canonical_master" {
			cfg.AutoRegisterCanonicalMaster = strings.TrimSpace(strings.ToLower(r.Value)) != "false"
		}
	}
	return cfg
}

func (s *Service) lookupCache(ctx context.Context, norm string) (*cacheRow, bool) {
	if s.cacheLookupFn != nil {
		return s.cacheLookupFn(ctx, norm)
	}
	if s.db == nil || norm == "" {
		return nil, false
	}
	var row cacheRow
	err := s.db.WithContext(ctx).Raw(`
		SELECT normalized_input, canonical_name, COALESCE(canonical_name_bn, '') AS canonical_name_bn,
		       COALESCE(suggested_short_name, '') AS suggested_short_name, COALESCE(vertical, '') AS vertical,
		       is_typo, confidence, master_product_id, source
		FROM catalog_spelling_cache
		WHERE normalized_input = ?
		LIMIT 1
	`, norm).Scan(&row).Error
	if err != nil || row.NormalizedInput == "" {
		return nil, false
	}
	go func(key string) {
		_ = s.db.Exec(`UPDATE catalog_spelling_cache SET hit_count = hit_count + 1, updated_at = NOW() WHERE normalized_input = ?`, key).Error
	}(norm)
	return &row, true
}

func (s *Service) findMasterCandidates(ctx context.Context, query string, limit int) []MasterCandidate {
	if s.db == nil || strings.TrimSpace(query) == "" {
		return nil
	}
	if limit <= 0 {
		limit = 5
	}
	var rows []MasterCandidate
	_ = s.db.WithContext(ctx).Raw(`
		SELECT id, name, COALESCE(name_bn, '') AS name_bn, COALESCE(short_name, '') AS short_name,
		       COALESCE(description, '') AS description, COALESCE(unit, '') AS unit,
		       COALESCE(images[1], '') AS image_url, default_price, COALESCE(vertical, '') AS vertical,
		       GREATEST(
		           similarity(LOWER(TRIM(name)), LOWER(TRIM(?))),
		           word_similarity(LOWER(TRIM(?)), LOWER(TRIM(name))) * 0.92
		       ) AS similarity
		FROM master_products
		WHERE is_active = true
		  AND (
		      LOWER(TRIM(name)) = LOWER(TRIM(?))
		      OR GREATEST(
		          similarity(LOWER(TRIM(name)), LOWER(TRIM(?))),
		          word_similarity(LOWER(TRIM(?)), LOWER(TRIM(name))) * 0.92
		      ) >= 0.28
		  )
		ORDER BY
		    (LOWER(TRIM(name)) = LOWER(TRIM(?))) DESC,
		    similarity DESC,
		    ABS(LENGTH(TRIM(name)) - LENGTH(TRIM(?))) ASC,
		    created_at ASC
		LIMIT ?
	`, query, query, query, query, query, query, query, limit).Scan(&rows).Error
	if rows == nil {
		return []MasterCandidate{}
	}
	for i := range rows {
		if strings.TrimSpace(rows[i].ShortName) == "" {
			rows[i].ShortName = GenerateShortCode(rows[i].Name)
		}
	}
	return rows
}

// LocalMatch performs 100% free (0 AI token) spelling & master catalog matching.
func (s *Service) LocalMatch(ctx context.Context, rawQuery, vertical string) LocalMatchResult {
	settings := s.GetSpellingSettings(ctx)
	norm := NormalizeInput(rawQuery)
	out := LocalMatchResult{
		Candidates:         []MasterCandidate{},
		SuggestedShortName: GenerateShortCode(rawQuery),
		AIMode:             settings.AIMode,
	}
	if len([]rune(norm)) < 3 {
		return out
	}

	// 1. Check permanent spelling cache first
	if hit, ok := s.lookupCache(ctx, norm); ok {
		out.Cached = true
		out.CacheSource = hit.Source
		if hit.SuggestedShortName != "" {
			out.SuggestedShortName = hit.SuggestedShortName
		}
		cand := MasterCandidate{
			Name:       hit.CanonicalName,
			NameBn:     hit.CanonicalNameBn,
			ShortName:  hit.SuggestedShortName,
			Vertical:   hit.Vertical,
			Similarity: hit.Confidence,
		}
		if hit.MasterProductID != nil {
			cand.ID = *hit.MasterProductID
		}
		if hit.IsTypo && NormalizeInput(hit.CanonicalName) != norm {
			out.IsLikelyTypo = true
			out.TopSuggestion = &cand
		} else {
			out.ExactMatch = &cand
		}
		out.Candidates = []MasterCandidate{cand}
		return out
	}

	// 2. Free PostgreSQL pg_trgm search against master_products
	cands := s.findMasterCandidates(ctx, rawQuery, 5)
	out.Candidates = cands
	if len(cands) > 0 {
		top := cands[0]
		if NormalizeInput(top.Name) == norm {
			out.ExactMatch = &top
			if top.ShortName != "" {
				out.SuggestedShortName = top.ShortName
			}
		} else if top.Similarity >= 0.35 {
			out.IsLikelyTypo = true
			out.TopSuggestion = &top
			if top.ShortName != "" {
				out.SuggestedShortName = top.ShortName
			}
		}
	}
	return out
}

// ResolveMasterAntiPollution returns the canonical name to register in master_products:
// NEVER registers an unverified typo — only returns a non-empty canonical name when verified.
func ResolveMasterAntiPollution(storeName, canonicalMasterName string, isVerified bool) (masterName string, shouldRegister bool) {
	c := strings.TrimSpace(canonicalMasterName)
	if c != "" {
		return c, true
	}
	if isVerified {
		s := strings.TrimSpace(storeName)
		if s != "" {
			return s, true
		}
	}
	return "", false
}

// EnsureCanonicalMasterProduct links or creates a master_products row using ONLY verified canonical spelling.
func EnsureCanonicalMasterProduct(ctx context.Context, db *gorm.DB, canonicalName, vertical string, defaultPrice int64, currency, shortName string) *uuid.UUID {
	if db == nil || strings.TrimSpace(canonicalName) == "" {
		return nil
	}
	var existingID uuid.UUID
	err := db.WithContext(ctx).Raw(
		`SELECT id FROM master_products WHERE LOWER(TRIM(name)) = LOWER(TRIM(?)) LIMIT 1`,
		canonicalName,
	).Scan(&existingID).Error
	if err == nil && existingID != uuid.Nil {
		return &existingID
	}
	// Check setting catalog.auto_register_canonical_master
	var autoReg string
	_ = db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = 'catalog.auto_register_canonical_master' LIMIT 1`).Scan(&autoReg).Error
	if strings.TrimSpace(strings.ToLower(autoReg)) == "false" {
		return nil
	}
	if strings.TrimSpace(vertical) == "" {
		vertical = "restaurant"
	}
	if strings.TrimSpace(currency) == "" {
		currency = "GBP"
	}
	if strings.TrimSpace(shortName) == "" {
		shortName = GenerateShortCode(canonicalName)
	}
	newID := uuid.New()
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO master_products (id, vertical, name, short_name, default_price, currency, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, true, NOW(), NOW())
	`, newID, vertical, strings.TrimSpace(canonicalName), shortName, defaultPrice, currency).Error; err != nil {
		return nil
	}
	return &newID
}
